// Package config manages application-wide and user-specific configurations
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/joho/godotenv"
	"github.com/rs/zerolog"
	"github.com/snehmatic/mindloop/internal/gamification"
	"github.com/snehmatic/mindloop/internal/log"
	"github.com/snehmatic/mindloop/internal/utils"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	dataDirOverrideMu sync.RWMutex
	dataDirOverride   string
)

// SetDataDirOverride sets an explicit directory for mindloop config and database storage.
// Passing an empty string clears the override and restores default resolution.
func SetDataDirOverride(dir string) {
	dataDirOverrideMu.Lock()
	dataDirOverride = dir
	dataDirOverrideMu.Unlock()
}

// GetUserConfigPath returns the path to the user configuration file
func GetUserConfigPath() string {
	dataDirOverrideMu.RLock()
	override := dataDirOverride
	dataDirOverrideMu.RUnlock()
	if override != "" {
		return filepath.Join(override, "user_config.yaml")
	}

	localFile := "user_config.yaml"
	if _, err := os.Stat(localFile); err == nil {
		return localFile
	}
	return GetDataDir() + "/" + localFile
}

// Version is set during build time via ldflags
var Version = "dev"

// GetDataDir returns the directory where mindloop data is stored
func GetDataDir() string {
	dataDirOverrideMu.RLock()
	override := dataDirOverride
	dataDirOverrideMu.RUnlock()
	if override != "" {
		if _, err := os.Stat(override); os.IsNotExist(err) {
			_ = os.MkdirAll(override, 0755)
		}
		return override
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	dir := homeDir + "/.mindloop"
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		_ = os.MkdirAll(dir, 0755)
	}
	return dir
}

// MindloopMode defines the operating mode of the application
type MindloopMode string

// AllModes contains the supported operating modes
var AllModes = [...]string{"local", "byodb", "api"}

var (
	Local = MindloopMode(AllModes[0])
	ByoDB = MindloopMode(AllModes[1])
	API   = MindloopMode(AllModes[2])
)

// Config mindloop Application global configuration
type Config struct {
	Mode     MindloopMode
	Port     string
	Name     string
	UserName string
	DBConfig DBConfig
	Logger   zerolog.Logger
}

// DBConfig holds database connection parameters
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

var once sync.Once
var cfg *Config

// InitConfig initializes the global application configuration
func InitConfig(name, mode, port string) {
	once.Do(func() { // singleton
		cfg = &Config{
			Name:     name,
			Port:     port,
			Mode:     MindloopMode(mode),
			DBConfig: DBConfig{},
			Logger:   log.Get(),
		}

		// Try to load user config
		uc := GetUserConfig()
		if uc.Name != "" {
			cfg.UserName = uc.Name
		}
		// Override mode if set in user config and not explicitly overridden by flag (which passed here)
		// For simplicity, we are not overriding mode here as it might conflict with flags
		// But we can check if DBConfig is needed
		if uc.Mode == "byodb" {
			cfg.DBConfig = uc.DbConfig
		}
		if mode == "api" {
			// init DB Config
			err := godotenv.Load()
			if err != nil {
				fmt.Printf("error loading .env file: %v\n", err)
			}
			cfg.DBConfig = DBConfig{
				Host:     utils.GetEnvOrDie("DB_HOST"),
				Port:     utils.GetEnvOrDie("DB_PORT"),
				User:     utils.GetEnvOrDie("DB_USER"),
				Password: utils.GetEnvOrDie("DB_PASS"),
				Name:     utils.GetEnvOrDie("DB_NAME"),
			}
		}

		cfg.Logger.Info().Msg("Mindloop global config has been set!")
	})
}

var userCfg UserConfig
var userCfgOnce sync.Once
var userCfgMu sync.RWMutex

// GetUserConfig returns a safe value copy of the singleton UserConfig
func GetUserConfig() UserConfig {
	userCfgOnce.Do(func() {
		userCfg = UserConfig{}
		_ = userCfg.ReadFromYAML()
	})

	userCfgMu.RLock()
	defer userCfgMu.RUnlock()
	return userCfg
}

// GetConfig returns the global configuration object
func GetConfig() *Config {
	return cfg
}

// UserConfig represents the persistent user preferences
type UserConfig struct {
	Name            string       `yaml:"name"`
	Mode            string       `yaml:"mode"`
	EditorWideWidth bool         `yaml:"editor_wide_width"`
	DbConfig        DBConfig     `yaml:"db_config"`
	FeatureFlags    FeatureFlags `yaml:"feature_flags"`
	PointsConfig    PointsConfig `yaml:"points_config"`
}

// FeatureFlags toggles specific application functionalities
type FeatureFlags struct {
	FocusCloud   bool `yaml:"focus_cloud"`
	HabitCloud   bool `yaml:"habit_cloud"`
	IntentCloud  bool `yaml:"intent_cloud"`
	JournalCloud bool `yaml:"journal_cloud"`
	NoteCloud    bool `yaml:"note_cloud"`
	// Gamification toggles the points and celebration system
	Gamification bool `yaml:"gamification"`
}

// PointsConfig stores the user-defined point values for each activity type
type PointsConfig struct {
	Focus             int `yaml:"focus"`
	Habit             int `yaml:"habit"`
	Intent            int `yaml:"intent"`
	Journal           int `yaml:"journal"`
	Quest             int `yaml:"quest"`
	Task              int `yaml:"task"`
	SubTask           int `yaml:"subtask"`
	MilestoneInterval int `yaml:"milestone_interval"`
}

// SetDefaults ensures that the UserConfig has sensible default values
func (uc *UserConfig) SetDefaults() {
	// Feature flags defaults
	// Note: in YAML, a missing bool is false.
	// If we want it true by default, we'd need a more complex check or just assume if file is missing.
	// For now, let's just force it to true if the config is newly initialized or missing the key.
	// Actually, if we just want it 'default enabled' for new users:
	if !uc.FeatureFlags.Gamification && uc.PointsConfig.Focus == 0 {
		uc.FeatureFlags.Gamification = true
	}

	if uc.PointsConfig.Focus == 0 {
		uc.PointsConfig.Focus = 10
	}
	if uc.PointsConfig.Habit == 0 {
		uc.PointsConfig.Habit = 5
	}
	if uc.PointsConfig.Intent == 0 {
		uc.PointsConfig.Intent = 10
	}
	if uc.PointsConfig.Journal == 0 {
		uc.PointsConfig.Journal = 5
	}
	if uc.PointsConfig.Quest == 0 {
		uc.PointsConfig.Quest = 5
	}
	if uc.PointsConfig.Task == 0 {
		uc.PointsConfig.Task = 3
	}
	if uc.PointsConfig.SubTask == 0 {
		uc.PointsConfig.SubTask = 1
	}
	uc.PointsConfig.MilestoneInterval = gamification.NormalizeMilestoneInterval(uc.PointsConfig.MilestoneInterval)
}

// ValidateUserConfig checks if the user configuration is valid and exists
func ValidateUserConfig(cmd *cobra.Command) {
	// check if user_config.yaml exists
	logger := log.Get()
	configPath := GetUserConfigPath()
	if utils.FileExists(configPath) {
		logger.Debug().Msgf("User config exists at %s", configPath)
	} else if cmd.Use != "configure" {
		utils.PrintWarnln("Warn: user config does not exist, create a new one or run `mindloop configure`.")
		logger.Warn().Msg("User config does not exist, warned user")
		os.Exit(0)
	}
}

// WriteToYAML persists the current UserConfig to a YAML file
func (uc UserConfig) WriteToYAML() {
	if err := uc.WriteToYAMLError(); err != nil {
		utils.PrintErrorln("Error writing user config to YAML")
		return
	}
	utils.PrintSuccessln("User config written to YAML successfully")
}

// WriteToYAMLError persists the current UserConfig with an atomic replacement.
func (uc UserConfig) WriteToYAMLError() error {
	marshalled, err := yaml.Marshal(uc)
	if err != nil {
		return fmt.Errorf("marshal user config: %w", err)
	}

	path := GetUserConfigPath()
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".user_config.yaml.tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary user config: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	if err := tmp.Chmod(0644); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("set temporary user config permissions: %w", err)
	}
	if _, err := tmp.Write(marshalled); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temporary user config: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temporary user config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary user config: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("replace user config: %w", err)
	}
	return nil
}

// UpdateUserConfig serializes read-modify-write updates to the user config.
func UpdateUserConfig(mutate func(*UserConfig) error) error {
	// ensure init
	_ = GetUserConfig()

	userCfgMu.Lock()
	defer userCfgMu.Unlock()

	if err := mutate(&userCfg); err != nil {
		return err
	}
	return userCfg.WriteToYAMLError()
}

// ReadFromYAML loads the UserConfig from a YAML file
func (uc *UserConfig) ReadFromYAML() error {
	data, err := os.ReadFile(GetUserConfigPath())
	if err != nil {
		uc.SetDefaults() // Set defaults even if file doesn't exist
		return fmt.Errorf("failed to read user config file: %w", err)
	}
	err = yaml.Unmarshal(data, uc)
	if err != nil {
		return fmt.Errorf("failed to unmarshal user config: %w", err)
	}
	uc.SetDefaults() // Ensure defaults for missing fields
	return nil
}
