package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
	"time"

	"github.com/gen2brain/beeep"
	"github.com/zenpaw-labs/skypaw/network"
	"github.com/zenpaw-labs/skypaw/utils"
	"github.com/zenpaw-labs/skypaw/utils/cfg"
	"github.com/zenpaw-labs/skypaw/utils/path_utils"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"charm.land/log/v2"
	"github.com/spf13/cobra"
	"github.com/zenpaw-labs/skypaw/ui"
)

var (
	semVersion       = "dev"
	optionalProvider int
	version          bool
	profiler         bool
	debugger         bool
	configLocation   bool
	install          bool
	location         string
	units            string
	hoursAfter       int
	hoursBefore      int
	singlelineoutput bool
	showVersion      bool
)

var rootCmd = &cobra.Command{
	Use:           "skypaw",
	Short:         "skypaw is minimal cli-tool for displaying current weather.",
	Long:          "skypaw is minimal open-source project, that displays weather from your current location. ",
	Args:          cobra.NoArgs,
	SilenceErrors: true,
	SilenceUsage:  true,
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := checkFlags(cmd); err != nil {
			return err
		}

		if profiler {
			stop := startProfiling()
			defer stop()
		}

		if install {
			err := path_utils.AddToPath()
			if err != nil {
				return err
			}
			if utils.GetRuntimeOs() == "windows" {
				fmt.Println("You may need to restart your PC or shell to apply changes.")
			}
			return nil
		}

		if configLocation {
			path := utils.GetConfigDir()
			fmt.Println(path)
			return nil
		}

		if version {
			fmt.Println(semVersion)
			if semVersion == "dev" {
				return nil
			}
			updatesAvailable, newVersion, err := utils.IsUpdatesAvailable(semVersion)
			if err != nil {
				return fmt.Errorf("An error occurred while checking for updates: %w", err)
			}
			if updatesAvailable {
				s := fmt.Sprintf("A new version is available: %s!\nUpdate with your packet manager or download it from GitHub: %s.", newVersion, network.GithubLatestReleasePage)
				fmt.Println(s)
			} else {
				fmt.Println("Already up to date.")
			}
			return nil
		}
		userCfg := InitConfig(cmd)
		network.SetTimeout(time.Duration(userCfg.RequestTimeout) * time.Second)

		if debugger || userCfg.AlwaysRunDebugger {
			closeLogger, err := startLogger()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: %v\n", err)
				log.SetOutput(io.Discard)
			} else {
				defer closeLogger()
				log.Info("Logger initialized successfully")
			}
		} else {
			log.SetOutput(io.Discard)
		}

		if userCfg.SingleLineOutput {
			line, err := ui.SingleLine(userCfg, semVersion)
			if err != nil {
				return err
			}
			_, err = lipgloss.Println(line)
			return err
		}

		beeep.AppName = "skypaw"
		p := tea.NewProgram(ui.InitialModel(userCfg, semVersion))
		_, err := p.Run()
		return err
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		lipgloss.Fprintln(os.Stderr, "❌ Error:", err)
		os.Exit(1)
	}
}

func InitConfig(cmd *cobra.Command) cfg.UserConfig {
	userCfg := cfg.LoadConfig()
	ui.ApplyColors(userCfg.Colors)
	if cmd.Flags().Changed("location") {
		userCfg.UserCity = location
	}

	if optionalProvider != -1 {
		userCfg.OptionalLocationProvider = optionalProvider
	}

	if cmd.Flags().Changed("units") {
		userCfg.Units = cfg.ParseUnitSystem(units)
	}

	if cmd.Flags().Changed("show-version") {
		userCfg.ShowVersion = showVersion
	}

	if cmd.Flags().Changed("single") {
		userCfg.SingleLineOutput = singlelineoutput
	}

	if cmd.Flags().Changed("hours-before") {
		userCfg.DiagramHoursBefore = hoursBefore
	}
	if cmd.Flags().Changed("hours-after") {
		userCfg.DiagramHoursAfter = hoursAfter
	}

	return userCfg
}

func checkFlags(cmd *cobra.Command) error {
	for _, f := range []struct {
		name      string
		value     int
		low, high int
	}{
		{"provider", optionalProvider, 1, 3},
		{"hours-before", hoursBefore, 0, cfg.MaxHoursBefore},
		{"hours-after", hoursAfter, 0, cfg.MaxHoursAfter},
	} {
		if cmd.Flags().Changed(f.name) && (f.value < f.low || f.value > f.high) {
			return fmt.Errorf("--%s must be between %d and %d", f.name, f.low, f.high)
		}
	}
	if !strings.EqualFold(units, "metric") && !strings.EqualFold(units, "imperial") {
		return fmt.Errorf("--units must be metric or imperial")
	}
	return nil
}

func init() {
	cobra.MousetrapHelpText = ""
	// General, User Settings
	rootCmd.Flags().StringVarP(&location, "location", "l", "", "location to check weather for.")
	rootCmd.Flags().IntVarP(&optionalProvider, "provider", "p", -1, "select a location detector provider: enter 1 for ipwho, 2 for ipapi and 3 for ipinfo.")
	rootCmd.Flags().StringVarP(&units, "units", "u", "metric", "measure units: metric or imperial")
	rootCmd.Flags().BoolVarP(&singlelineoutput, "single", "s", false, "single line output")
	rootCmd.Flags().BoolVar(&showVersion, "show-version", false, "shows the version in the corner of the main screen")
	rootCmd.Flags().IntVar(&hoursBefore, "hours-before", 2, "hours of past data on temperature graph")
	rootCmd.Flags().IntVar(&hoursAfter, "hours-after", 6, "hours of future data on temperature graph")

	// Service flags
	rootCmd.Flags().BoolVarP(&version, "version", "v", false, "displays current version of the app.")
	rootCmd.Flags().BoolVarP(&install, "install", "i", false, "adding the app to your path directory to run everywhere.")
	rootCmd.Flags().BoolVarP(&configLocation, "config", "c", false, "displays path to your config file.")

	// Debug flags
	rootCmd.Flags().BoolVarP(&profiler, "profiler", "P", false, "enables the profiler of cpu and memory.")
	rootCmd.Flags().BoolVarP(&debugger, "debugger", "D", false, "enables writing actions to .log file.")
}

func startProfiling() func() {
	t := time.Now().Format("20060102_150405")
	p := fmt.Sprintf("SKP_%s", t)
	path := filepath.Join(utils.GetConfigDir(), "profiler", p)
	_ = os.MkdirAll(path, 0755)

	cpuFile, _ := os.Create(filepath.Join(path, "cpu.prof"))

	pprof.StartCPUProfile(cpuFile)

	return func() {
		pprof.StopCPUProfile()
		cpuFile.Close()
		memFile, _ := os.Create(filepath.Join(path, "mem.prof"))
		runtime.GC()
		pprof.WriteHeapProfile(memFile)
		defer memFile.Close()
	}
}

func startLogger() (func(), error) {
	t := time.Now().Format("20060102_150405")
	fileName := fmt.Sprintf("SKP_%s.log", t)

	path := filepath.Join(utils.GetConfigDir(), "debugger")

	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, fmt.Errorf("failed to create debug directory: %w", err)
	}

	logFile, err := os.Create(filepath.Join(path, fileName))
	if err != nil {
		return nil, fmt.Errorf("failed to create log file: %w", err)
	}

	log.SetOutput(logFile)
	log.SetLevel(log.DebugLevel)
	log.SetReportTimestamp(true)
	log.SetFormatter(log.LogfmtFormatter)

	closeFn := func() {
		logFile.Close()
	}

	return closeFn, nil
}
