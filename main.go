package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

/* TODO parse:
* more/better dedup groups in archSplit?


* get rid of all of those "invalid type"s

 */

// just what's considered to have first-class support (all of these are available after 1.5)
// for line in $(go tool dist list -json | jq -r '.[] | select(.FirstClass == true) | .GOOS + "-" + .GOARCH'); do echo $line; echo ${line}-cgo; done | jq -Rsc 'split("\n") | .[:-1]'
var architectures []string
var architectureSet Set[string]
var buildConstraints map[string]map[string]bool

func dirwalk(ch chan<- string) {
	for dir := range dirWalkF {
		ch <- dir
	}
	close(ch)
}

func dirWalkF(yield func(V string) bool) {
	var st stack[string]
	st.push(".")

	for {
		root, success := st.pop()
		if !(success && yield(root)) {
			return
		}

		var subdirs []string

		for _, entry := range check1(os.ReadDir(root)) {
			if !entry.IsDir() {
				continue
			}
			dirName := entry.Name()
			if !filteredDirs[dirName] {
				subdirs = append(subdirs, filepath.Join(root, dirName))
			}
		}

		st.pushMultipleRev(subdirs)
	}
}

// extract parts common to subsets of architectures into separate architecture
// and remove said parts from the constituent architectures of the group
func archSplit(pkgArchs map[string]*pkgData) {
	// only has "all" architecture, skip
	if _, hasAll := pkgArchs["all"]; hasAll {
		if len(pkgArchs) != 1 {
			panic(0)
		}
		return
	}

	postMerge(func(arch string) bool { return true }, pkgArchs, "all")

	for _, sl := range [][]string{{"unix"}, knownOS, knownArch, {"cgo"}} {
		for _, tagStr := range sl {
			postMerge(func(arch string) bool { return buildConstraints[arch][tagStr] }, pkgArchs, tagStr)
		}
	}

	for _, sl := range [][]string{knownOS, knownArch} {
		for _, tagStr := range sl {
			postMerge(func(arch string) bool {
				tags := buildConstraints[arch]
				return tags[tagStr] && tags["cgo"]
			}, pkgArchs, tagStr+"-cgo")
		}
	}
}

// group up results by archFilter, get items in every arch in the group, and extract to separate "arch"
func postMerge(archFilter func(string) bool, pkgArchs map[string]*pkgData, name string) {
	var filtered *pkgData

	for arch, pkgD := range pkgArchs {
		if !(architectureSet.Contains(arch) && archFilter(arch)) {
			continue
		}

		if filtered == nil {
			filtered = pkgD.Clone()
		} else {
			filtered.AndIn(pkgD)
		}

		if filtered.empty() {
			// found nothing
			return
		}
	}

	if filtered == nil {
		// found nothing
		return
	}

	// remove false positives
	for arch, pkgD := range pkgArchs {
		if !(architectureSet.Contains(arch) && !archFilter(arch)) {
			continue
		}
		filtered.AndNotIn(pkgD)
		if filtered.empty() {
			// only false positives
			return
		}
	}

	// remove duplicates
	for arch, pkgD := range pkgArchs {
		if !(architectureSet.Contains(arch) && archFilter(arch)) {
			continue
		}
		pkgD.NotIn(filtered)
		if pkgD.empty() {
			delete(pkgArchs, arch)
		}
	}

	pkgArchs[name] = filtered
}

func pkgFilter(inCh <-chan string, outCh chan<- buildInfo, wg *sync.WaitGroup) {
	fset := token.NewFileSet()
	for path := range inCh {
		astPkgs := check1(parser.ParseDir(fset, path, nil, parser.PackageClauseOnly|parser.ParseComments))

		for key, astPkg := range astPkgs {
			if strings.HasSuffix(astPkg.Name, "_test") || astPkg.Name == "builtin" {
				delete(astPkgs, key)
			}
		}

		if len(astPkgs) == 0 {
			continue
		}

		for _, arch := range architectures {
			outCh <- buildInfo{arch: arch, path: path}
		}
	}

	wg.Done()
}

func pkgBuild(inCh <-chan buildInfo, outCh chan<- pkgArch, wg *sync.WaitGroup) {
	conf := packages.Config{
		Mode: packages.NeedTypes | packages.NeedDeps | packages.NeedImports,
	}

	for bi := range inCh {
		conf.Env = getEnv(bi.arch)
		conf.Dir = bi.path
		conf.ParseFile = parseDiscardFuncBody
		newPkg := check1(packages.Load(&conf, bi.path))
		if len(newPkg) != 1 {
			panic(len(newPkg))
		}
		outCh <- pkgArch{pkg: newPkg[0].Types, arch: bi.arch}
	}

	wg.Done()
}

// also filters dupes
func pkgDeps(inCh <-chan pkgArch, outCh chan<- pkgArch, wg *sync.WaitGroup) {
	for pa := range inCh {
		for _, dep := range typeutil.Dependencies(pa.pkg) {
			key := fmt.Sprintf("%s-%s", dep.Path(), pa.arch)
			if !pkgSeen(key) {
				outCh <- pkgArch{pkg: dep, arch: pa.arch}
			}
		}
	}

	wg.Done()
}

func pkgExtract(inCh <-chan pkgArch, outCh chan<- pkgDataArch, wg *sync.WaitGroup) {
	for pa := range inCh {
		pkg := newPkgData()
		scope := pa.pkg.Scope()
		for _, name := range scope.Names() {
			pkg.processObject(scope.Lookup(name))
		}

		outCh <- pkgDataArch{pkgD: pkg, arch: pa.arch}
	}

	wg.Done()
}

var pkgSeenMap sync.Map

func pkgSeen(key string) bool {
	_, alreadyPresent := pkgSeenMap.Swap(key, struct{}{})
	return alreadyPresent
}

func pkgMerge(inCh <-chan pkgDataArch, outPath string) map[string]*pkgData {
	allPkgs := make(map[string]*pkgData, len(buildConstraints))
	for _, arch := range architectures {
		allPkgs[arch] = newPkgData()
	}

	for pa := range inCh {
		allPkgs[pa.arch].MergeIn(pa.pkgD)
	}

	archSplit(allPkgs)

	for arch, pkgD := range allPkgs {
		if pkgD.empty() {
			delete(allPkgs, arch)
		}
	}

	data := check1(json.Marshal(allPkgs))
	check(os.WriteFile(outPath, data, 0o666))

	return allPkgs
}

func outputStats(allPkgs map[string]*pkgData) {
	pkgCount := 0
	funcCount := 0
	dataTypeCount := 0

	for _, pkgD := range allPkgs {
		pkgCount++
		funcCount += len(pkgD.Funcs)
		dataTypeCount += len(pkgD.Types)
	}

	fmt.Printf("Elapsed: %d ms\n", (time.Now().UnixMilli() - startMS))
	fmt.Printf("Packages: %d\nFunctions: %d\nData types: %d\n", pkgCount, funcCount, dataTypeCount)
}

func closeChanWait[T any](wg *sync.WaitGroup, ch chan T) {
	wg.Wait()
	close(ch)
}

const BUFSIZE = 1000

var (
	goVersion     string
	getCgo        bool
	startMS       int64 = time.Now().UnixMilli()
	noReturnFuncs Set[string]
)

func lateInit() {
	architectures = getArchitectures()
	architectureSet = makeSet(architectures)
	buildConstraints = getBuildConstraints()
}

func readNoReturnFuncs(fname string) {
	if len(fname) == 0 {
		return
	}
	file, err := os.Open(fname)
	if err != nil {
		return
	}
	defer file.Close()

	lines := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())
		if len(text) == 0 || strings.HasPrefix(text, "#") {
			continue
		}
		lines = append(lines, text)
	}
	noReturnFuncs = makeSet(lines)
}

func main() {
	var (
		sourceRoot   string
		noReturnFile string
		outPath      string
	)

	flag.StringVar(&sourceRoot, "src", "", "path to directory with source code to examine")
	flag.StringVar(&outPath, "out", "", "path to file to dump json results in")
	flag.StringVar(&goVersion, "version", strings.Split(runtime.Version(), " ")[0], "go version to use, in go1.${minor}.${patch} format")
	flag.BoolVar(&getCgo, "get_cgo", false, "get per-arch cgo definitions")
	flag.StringVar(&noReturnFile, "noret", "", "path to text file with names of functions that do not return")
	flag.Parse()
	if sourceRoot == "" || outPath == "" {
		flag.PrintDefaults()
		return
	}
	readNoReturnFuncs(noReturnFile)

	//runtime.GOMAXPROCS(1)
	numProcs := runtime.GOMAXPROCS(0)

	lateInit()

	absOutPath := check1(filepath.Abs(outPath))
	check(os.Chdir(sourceRoot))

	dirChan := make(chan string, BUFSIZE)
	filteredChan := make(chan buildInfo, BUFSIZE)
	buildChan := make(chan pkgArch, BUFSIZE)
	depsChan := make(chan pkgArch, BUFSIZE)
	extractedChan := make(chan pkgDataArch, BUFSIZE)

	var pkgParseWg, buildWg, depsWg, pkgExtractWg sync.WaitGroup
	for _, wg := range []*sync.WaitGroup{&pkgParseWg, &buildWg, &depsWg, &pkgExtractWg} {
		wg.Add(numProcs)
	}

	go dirwalk(dirChan)

	for range numProcs {
		go pkgFilter(dirChan, filteredChan, &pkgParseWg)
		go pkgBuild(filteredChan, buildChan, &buildWg)
		go pkgDeps(buildChan, depsChan, &depsWg)
		go pkgExtract(depsChan, extractedChan, &pkgExtractWg)
	}

	go closeChanWait(&pkgParseWg, filteredChan)
	go closeChanWait(&buildWg, buildChan)
	go closeChanWait(&depsWg, depsChan)
	go closeChanWait(&pkgExtractWg, extractedChan)

	allPkgs := pkgMerge(extractedChan, absOutPath)

	outputStats(allPkgs)
}
