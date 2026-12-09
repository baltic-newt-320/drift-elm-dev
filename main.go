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

// Represent a data file and the associated data path, "local path"
// (e.g. meshes/x/foo.nif), and the type of file it is (directory, file).
type dataFile struct {
	path      string
	localPath string
}

// Is the given `dataFile` a valid plugin file?
func (d *dataFile) isPlugin() bool {
	f := strings.ToLower(d.localPath)
	return strings.HasSuffix(f, ".bsa") || strings.HasSuffix(f, ".esm") || strings.HasSuffix(f, ".esp") || strings.HasSuffix(f, ".omwaddon")
}

// Represents attributes related to a configured data path: `files` for strings
// representing full paths to files within a data path, `plugins` for strings
// representing found plugin files, `order` an int for the numerical load order
// of the data path, and `path` which a string that is the path itself.
type dataDir struct {
	files   []*dataFile
	plugins []string
	order   int
	path    string
}

// Given a string `d` that represents a data path root, a string `p` that represents a
// top-level data directory, and a struct pointer `dp` that represents tha `dataDir`
// object: do `filepath.Walk` on `p` and list out all files within it, recursively.
// func checkDataDirs(d string, p string, dp *dataDir, gc *gameConfig) error {
func (d *dataDir) checkDataDirs(gc *gameConfig) error {
	pathContent, err := ioutil.ReadDir(d.path)
	for _, pc := range pathContent {
		if pc.IsDir() {
			_ = filepath.Walk(filepath.Join(d.path, pc.Name()),
				func(filePath string, info os.FileInfo, err error) error {
					if err != nil {
						return err
					}

					localPath := strings.Replace(filePath, d.path, "", -1)
					nfo, _ := os.Stat(filePath)
					if !nfo.IsDir() {
						//TODO: Maybe ignore certain files
						df := &dataFile{
							path:      filePath,
							localPath: localPath,
						}
						d.files = append(d.files, df)

						// Does gc.dataFiles already have this localPath stored as a key? If
						// so, check for an overwrite and log as needed.
						// THANKS: https://stackoverflow.com/a/2050629
						val, ok := alreadySaved(df.localPath, gc.dataFiles)
						if ok {
							gc.registerReplacement(df, val)
						}
						gc.dataFiles[localPath] = df

					}
					return nil
				})

		} else {
			// This is a file, not a dir.
			df := &dataFile{
				path:      filepath.Join(d.path, pc.Name()),
				localPath: pc.Name(),
			}
			val, ok := alreadySaved(df.localPath, gc.dataFiles)
			if ok {
				gc.registerReplacement(df, val)
			}
			gc.dataFiles[df.localPath] = df

			if df.isPlugin() {
				gc.contentFiles = append(gc.contentFiles, &contentFile{
					file: df.localPath,
					path: df.path,
				})
			}
		}
	}
	return err
}

// Processed configuration for a given openmw.cfg file. Data paths, content
// files, and what was replaced by what is available.
type gameConfig struct {
	dataDirs      []*dataDir
	contentFiles  []*contentFile
	replacedFiles []*replacedFile
	dataFiles     map[string]*dataFile
	badPaths      []string
}

// Helper method for storing details about when one file replaces another.
func (g *gameConfig) registerReplacement(new *dataFile, old *dataFile) {
	g.replacedFiles = append(g.replacedFiles, &replacedFile{
		dir:           old.path,
		path:          new.localPath,
		replacedByDir: new.path,
	})
	log.Printf("\"%s\" replaced by: %s", old.path, new.path)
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
	log     string
	verbose bool
}

// Helper method to detect if a particular `localPath` has already been stored.
func alreadySaved(localPath string, files map[string]*dataFile) (*dataFile, bool) {
	if val, ok := files[localPath]; ok {
		return val, ok
	}
	return &dataFile{}, false
}

// Format a given string `dp` which is a `data=` entry from an openmw.cfg file
// as just the path with no extra quotes or anything. Check that it's a real
// thing, then scan it for files.
func checkDataPath(dp string, dataOrder int, gc *gameConfig) (*dataDir, error) {
	// Format the path...
	p := strings.Replace(dp, "data=", "", -1)
	p = strings.Trim(p, "'")
	p = strings.Trim(p, "\"")

	log.Printf("Checking data path: %v", p)

	_, err := os.Stat(p)
	if os.IsNotExist(err) {
		gc.badPaths = append(gc.badPaths, p)
		return &dataDir{}, err
	}

	d := &dataDir{
		files:   []*dataFile{},
		plugins: []string{},
		order:   dataOrder,
		path:    p,
	}
	d.checkDataDirs(gc)

	return d, err
}

// Return a string representing the default location of the `openmw.cfg` file.
// It should do the right thing on several OSes.
func defaultCfgAndLog() (string, string) {
	var cfg, log string
	rightNow := time.Now().Format("2006-01-02-15:04:05")
	thisOS := runtime.GOOS

	switch thisOS {
	case "linux":
		cfg = fmt.Sprintf("%s/.config/openmw/openmw.cfg", os.Getenv("HOME"))
		log = fmt.Sprintf("%s/.config/openmw/validator-%s.log", os.Getenv("HOME"), rightNow)

	case "darwin":
		cfg = fmt.Sprintf("%s/Library/Preferences/openmw/openmw.cfg", os.Getenv("HOME"))
		log = fmt.Sprintf("%s/Library/Preferences/openmw/validator-%s.log", os.Getenv("HOME"), rightNow)

	case "windows":
		u, _ := user.Current()
		cfg = fmt.Sprintf("C:\\Users\\%s\\Documents\\My Games\\OpenMW\\openmw.cfg", u.Name)
		log = fmt.Sprintf("C:\\Users\\%s\\Documents\\My Games\\OpenMW\\validator-%s.log", u.Name, rightNow)

	default:
		// What OS is this?!
		cfg = fmt.Sprintf("%s/.config/openmw/openmw.cfg", os.Getenv("HOME"))
		log = fmt.Sprintf("%s/.config/openmw/validator-%s.log", os.Getenv("HOME"), rightNow)
	}
	return cfg, log
}

// Parse CLI args, return a `runConfig`.
func parseArgs() runConfig {
	var c runConfig
	cfgPath, logPath := defaultCfgAndLog()
	c.log = logPath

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
	dataDirCount := 1
	d := readCfgFile(runCfg.cfg)
	g := &gameConfig{
		dataDirs:      []*dataDir{},
		contentFiles:  []*contentFile{},
		replacedFiles: []*replacedFile{},
		dataFiles:     map[string]*dataFile{},
	}

	if len(d.contentItems) == 0 || len(d.dataPaths) == 0 {
		log.Println("No valid data or content was found in the given cfg file!")
		return
	}

	log.Println("Checking all data paths...")
	for _, p := range d.dataPaths {
		dp, err := checkDataPath(p, dataDirCount, g)
		if err != nil {
			// Most likely this path didn't actually exist..
			log.Println(err)

		} else {
			dataDirCount++
			g.dataDirs = append(g.dataDirs, dp)
		}
	}

	log.Println()
	log.Println("Reviewing all data paths...")
	log.Println()

	var totalFiles int
	var totalPlugins int

	for _, p := range g.dataDirs {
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

	log.Println()
	log.Printf("Total files found: %d", totalFiles)
	log.Printf("Total plugins found: %v", len(g.contentFiles))
	log.Printf("replaced count: %v", len(g.replacedFiles))
	log.Println()

	if len(g.badPaths) > 0 {
		log.Printf("Bad data paths count: %v", len(g.badPaths))
		log.Println("The following data paths have been configured but are not readable:")
		log.Println()
		for _, bp := range g.badPaths {
			log.Println(bp)
		}
		log.Println()
	}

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

		file, err := os.OpenFile(runCfg.log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0666)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
		log.SetOutput(file)

		runValidations(runCfg)

		msPerSec := 1000
		secPerMin := 60
		end := time.Now()
		elapsed := end.Sub(start)
		totalMs := int(elapsed.Milliseconds())
		totalSecs := totalMs / msPerSec
		totalMins := totalSecs / secPerMin

		leftoverMs := totalMs - totalSecs*msPerSec
		leftoverSecs := totalSecs - totalMins*secPerMin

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
		fmt.Printf("Validation completed, log written to: %s\n", runCfg.log)
	}
}
