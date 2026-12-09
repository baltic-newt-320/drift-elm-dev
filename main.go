package main

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	flag "github.com/spf13/pflag"
)

// Represents data extracted from a given openmw.cfg file.
type cfgData struct {
	contentItems []string
	dataPaths    []string
}

//TODO
type contentFile struct {
	file string
	// order int
	path string
}

// Represents attributes related to a configured data path: `files` for strings
// representing full paths to files within a data path, `plugins` for strings
// representing found plugin files, `order` an int for the numerical load order
// of the data path, and `path` which a string that is the path itself.
type dataPath struct {
	files   []string
	plugins []string
	order   int
	path    string
}

// Processed configuration for a given openmw.cfg file. Data paths, content
// files, and what was replaced by what is available.
type gameConfig struct {
	dataPaths     []*dataPath
	contentFiles  []*contentFile
	replacedFiles []*replacedFile
	dataFiles     *map[string]string
}

// Strings representing data paths (e.g. `/meshes/x/foobar.nif`) that have been
// replaced, and the data dirs of the replaced and replacing files.
type replacedFile struct {
	dir           string
	path          string
	replacedByDir string
}

// Program run configuration including `cfg` which is a raw string of openmw.cfg
// data, `help` which is a bool dictating whether or not to show the help text,
// and `verbose` which handles output levels.
type runConfig struct {
	cfg     string
	help    bool
	verbose bool
}

// Given a string `d` that represents a data path root, a string `p` that represents a
// top-level data directory, and a struct pointer `dp` that represents tha `dataPath`
// object: do `filepath.Walk` on `p` and list out all files within it, recursively.
func checkDataDirs(d string, p string, dp *dataPath, gc *gameConfig) error {
	fullPath := filepath.Join(d, p)
	err := filepath.Walk(fullPath,
		func(filePath string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}

			localPath := strings.Replace(filePath, d, "", -1)
			_ = checkForOverwrite(d, filePath, localPath, gc)
			dp.files = append(dp.files, filePath)
			// gc.dataFiles[localPath] = d
			//TODO: need to fill that map to set definitive path values
			log.Printf("localPath: %v", localPath)
			return nil
		})
	return err
}

// Given a data path string `dp`, a file path string `fp`, and a pointer to a
// gameConfig, see if the file found at `fp` overwrites any previously found
// file.  If so, append it to the slice of `replacedFile`s.
func checkForOverwrite(dp string, fp string, lp string, gc *gameConfig) bool {
	// localPath := strings.Replace(fp, dp, "", -1)
	match := false
	var matches []string

	//TODO: there has to be a better way to do this.
	// Re-examine all stored data paths, and all files within each one... this
	// is a very expensive task and doesn't scale well...
	for _, ddp := range gc.dataPaths {
		for _, f := range ddp.files {
			info, _ := os.Stat(f)
			if !info.IsDir() {
				match = strings.HasSuffix(f, lp)
				if match {
					matches = append(matches, f)
				}
			}
		}
	}

	match = len(matches) > 0
	if match {
		// gc.replaced[localPath] = true
		lastMatch := matches[len(matches)-1]
		gc.replacedFiles = append(gc.replacedFiles, &replacedFile{
			dir:           strings.Replace(lastMatch, lp, "", -1),
			path:          lp,
			replacedByDir: dp,
		})
	}

	return match
}

// Format a given string `dp` which is a `data=` entry from an openmw.cfg file
// as just the path with no extra quotes or anything. Check that it's a real
// thing, then scan it for files.
func checkDataPath(dp string, dataOrder int, gc *gameConfig) (*dataPath, error) {
	// Format the path...
	p := strings.Replace(dp, "data=", "", -1)
	p = strings.Trim(p, "'")
	p = strings.Trim(p, "\"")

	log.Printf("Checking data path: %v", p)

	_, err := os.Stat(p)
	if os.IsNotExist(err) {
		return &dataPath{}, err
	}

	df, err := ioutil.ReadDir(p)
	d := &dataPath{order: dataOrder, path: p}

	for _, f := range df {
		if f.IsDir() {
			checkDataDirs(p, f.Name(), d, gc)

		} else {
			if isPlugin(f.Name()) {
				d.plugins = append(d.plugins, f.Name())
			}
		}
	}

	return d, err
}

// Return a string representing the default location of the `openmw.cfg` file.
// It should do the right thing on several OSes.
func defaultCfg() string {
	var p string
	thisOS := runtime.GOOS

	switch thisOS {
	case "linux":
		p = fmt.Sprintf("%s/.config/openmw/openmw.cfg", os.Getenv("HOME"))

	case "darwin":
		p = fmt.Sprintf("%s/Library/Preferences/openmw/openmw.cfg", os.Getenv("HOME"))

	case "windows":
		u, _ := user.Current()
		p = fmt.Sprintf("C:\\Users\\%s\\Documents\\My Games\\OpenMW\\openmw.cfg", u.Name)

	default:
		// What OS is this?!
		p = fmt.Sprintf("%s/.config/openmw/openmw.cfg", os.Getenv("HOME"))
	}
	return p
}

// Is the given `fileName` a valid plugin file?
func isPlugin(fileName string) bool {
	f := strings.ToLower(fileName)
	return strings.HasSuffix(f, ".bsa") || strings.HasSuffix(f, ".esm") || strings.HasSuffix(f, ".esp") || strings.HasSuffix(f, ".omwaddon")
}

// Parse CLI args, return a `runConfig`.
func parseArgs() runConfig {
	var c runConfig
	cfgPath := defaultCfg()

	s := flag.StringP("cfg", "c", cfgPath, "Path to an openmw.cfg file to validate")
	flag.BoolVarP(&c.help, "help", "h", false, "Show the usage information for this program")
	flag.BoolVarP(&c.verbose, "verbose", "v", false, "Show verbose output")
	flag.Parse()

	if s == nil {
		// Default
		c.cfg = cfgPath
	} else {
		// User-supplied
		c.cfg = *s
	}

	//TODO: verify c.cfg exists
	return c
}

// Print the program usage.
func printHelp() {
	fmt.Println("usage: openmw-validator [-h] [-v] [-c CFG_FILE]")
	fmt.Println()
	fmt.Println("Validate an openmw.cfg file and ensure that configured data directories and plugins exist and are usable, report any issues.")
	fmt.Println()
	flag.PrintDefaults()
}

// Read the given `filePath`, if it's a valid `openmw.cfg` file return the
// related `cfgData`.
func readCfgFile(filePath string) cfgData {
	var d cfgData

	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Printf("[ ERROR ] The given cfg file does not exist: %s", filePath)
	}

	splitData := strings.Split(string(data), "\n")
	contentItems := make([]string, 0)
	dataPaths := make([]string, 0)

	for _, line := range splitData {
		if strings.HasPrefix(line, "data=") {
			dataPaths = append(dataPaths, string(line))
		}
		if strings.HasPrefix(line, "content=") {
			contentItems = append(contentItems, string(line))
		}
	}

	d.contentItems = contentItems
	d.dataPaths = dataPaths

	return d
}

// Given the raw cfg data and program config, do validating on the cfg file (and
// all related work).
func runValidations(runCfg runConfig) {
	log.Println("Welcome to the OpenMW validator!")
	dataPathCount := 1
	d := readCfgFile(runCfg.cfg)
	g := &gameConfig{
		dataPaths:     []*dataPath{},
		contentFiles:  []*contentFile{},
		replacedFiles: []*replacedFile{},
		dataFiles:     &map[string]string{},
	}

	if len(d.contentItems) == 0 || len(d.dataPaths) == 0 {
		fmt.Println("No valid data or content was found in the given cfg file!")
		return
	}

	log.Println("Checking all data paths...")
	for _, p := range d.dataPaths {
		dp, err := checkDataPath(p, dataPathCount, g)
		if err != nil {
			// Most likely this path didn't actually exist..
			log.Println(err)

		} else {
			dataPathCount++
			g.dataPaths = append(g.dataPaths, dp)
		}
	}

	log.Println("Reviewing all data paths...")

	var totalFiles int
	var totalPlugins int

	for _, p := range g.dataPaths {
		var fileWord string
		var pluginWord string

		fileCount := len(p.files)
		pluginCount := len(p.plugins)

		totalFiles += fileCount
		totalPlugins += pluginCount

		if fileCount > 1 || fileCount == 0 {
			fileWord = "files"
		} else {
			fileWord = "file"
		}

		if pluginCount > 1 || pluginCount == 0 {
			pluginWord = "plugins"
		} else {
			pluginWord = "plugin"
		}

		log.Printf("Data path #%d \"%s\" has %d %s and %d %s", p.order, p.path, fileCount, fileWord, pluginCount, pluginWord)
	}

	log.Printf("Total files found: %d", totalFiles)
	log.Printf("Total plugins found: %d", totalPlugins)
	log.Printf("replaced count: %v", len(g.replacedFiles))
	// log.Printf("replaced: %v", g.replaced)

	//TODO: also write this to a log file
	// for _, r := range g.replacedFiles {
	// 	log.Printf("\"%s\" from \"%s\" was replaced by \"%s\"", r.path, r.dir, r.replacedByDir)
	// }

	//DONE: Read cfg file, get data= and content= lines
	//DONE: check all data paths
	//DONE: does each path exist ~~and contain a data folder? eg meshes, etc~~
	//DONE: store all files found, report if a found file was already stored
	//DONE: store data dir path for each found file, so what overwrites what can be reported
	//DONE: store any found plugins and their path

	//TODO: check each plugin, was it found?
	//TODO: Read .bsa files
	//TODO: report back on what mod was overwitten by what other mod (specifically, what files)
	//TODO: write it to $HOME/.config/openmw/validator-$timestamp.log and print that location when finished working
	//TODO: do we care about case-sensitivity? Maybe log those matches
}

// MAIN!
func main() {
	runCfg := parseArgs()

	if runCfg.help {
		printHelp()
	} else {
		start := time.Now()
		runValidations(runCfg)
		end := time.Now()
		elapsed := end.Sub(start)
		totalMs := int64(elapsed.Milliseconds())
		totalSecs := totalMs / 1000
		totalMins := totalSecs / 60

		leftoverMs := totalMs - totalSecs*1000
		leftoverSecs := totalSecs - totalMins*60

		minuteWord := "minute"
		secondWord := "second"
		millisWord := "millisecond"

		if totalMins == 0 || totalMins > 1 {
			minuteWord += "s"
		}
		if leftoverSecs == 0 || leftoverSecs > 1 {
			secondWord += "s"
		}
		if leftoverMs == 0 || leftoverMs > 1 {
			millisWord += "s"
		}

		log.Println("Validation completed!")
		log.Printf("Elapsed: %d %s, %d %s, %d %s", totalMins, minuteWord, leftoverSecs, secondWord, leftoverMs, millisWord)
	}
}
