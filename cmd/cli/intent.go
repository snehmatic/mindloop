package cli

import (
	"errors"
	"time"

	"github.com/snehmatic/mindloop/internal/config"
	"github.com/snehmatic/mindloop/internal/core/intent"
	"github.com/snehmatic/mindloop/internal/nlp"
	"github.com/snehmatic/mindloop/internal/utils"
	"github.com/snehmatic/mindloop/models"
	"github.com/spf13/cobra"
)

var (
	intentService *intent.Service
)

// parent intent command
var intentCmd = &cobra.Command{
	Use:     "intent",
	Short:   "Manage your intents",
	Example: `mindloop intent start "Get this work done"`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		intentService = intent.NewService(intent.NewSQLRepository(gdb))
	},
}

// start intent subcommand
var intentStartCmd = &cobra.Command{
	Use:     "start",
	Short:   "Start a new intent",
	Example: `mindloop intent start "Get this work done"`,
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		dueStr, _ := cmd.Flags().GetString("due")
		dueDate, err := nlp.ParseDueDate(dueStr)
		if err != nil {
			utils.PrintErrorln("Invalid --due date:", err)
			return
		}

		// start the intent
		created, err := intentService.StartIntentWithDueDate(args[0], dueDate)
		if err != nil {
			utils.PrintErrorln("Error starting intent:", err)
			ac.Logger.Error().Msgf("Error starting intent: %v", err)
			if !errors.Is(err, intent.ErrOngoingIntentExists) {
				utils.PrintInfoln("Please try again or check your database connection.")
			}
			return
		}
		if created.DueDate != nil {
			utils.PrintSuccessf("Intent '%s' started successfully with id %d (due %s)!\n", created.Name, created.ID, created.DueDate.Format("2006-01-02"))
		} else {
			utils.PrintSuccessf("Intent '%s' started successfully with id %d!\n", created.Name, created.ID)
		}
		ac.Logger.Info().Msgf("Intent '%s' started successfully with id %d!", created.Name, created.ID)
	},
}

// set/clear due date on an intent
var intentDueCmd = &cobra.Command{
	Use:     "due [id] [date]",
	Short:   "Set or clear an intent's due date",
	Example: `mindloop intent due 10 2026-12-31`,
	Args:    cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
		clearDue, _ := cmd.Flags().GetBool("clear")
		var dueDate *time.Time
		if !clearDue {
			if len(args) < 2 {
				utils.PrintWarnln("Provide a due date (YYYY-MM-DD or natural language) or pass --clear.")
				return
			}
			var err error
			dueDate, err = nlp.ParseDueDate(args[1])
			if err != nil {
				utils.PrintErrorln("Invalid due date:", err)
				return
			}
		}

		updated, err := intentService.SetIntentDueDate(args[0], dueDate)
		if err != nil {
			utils.PrintErrorln("Error updating intent due date:", err)
			return
		}
		if updated.DueDate != nil {
			utils.PrintSuccessf("Updated due date for intent %d to %s\n", updated.ID, updated.DueDate.Format("2006-01-02"))
		} else {
			utils.PrintSuccessf("Cleared due date for intent %d\n", updated.ID)
		}
	},
}

// list intent subcommand
var intentListCmd = &cobra.Command{
	Use:     "list",
	Short:   "List all intents",
	Example: `mindloop intent list`,
	Run: func(cmd *cobra.Command, args []string) {
		intents, err := intentService.ListIntents()
		if err != nil {
			utils.PrintErrorln("Error fetching intents:", err)
			ac.Logger.Error().Msgf("Error fetching intents: %v", err)
			utils.PrintInfoln("Please check your database connection or try again later.")
			return
		}
		if len(intents) == 0 {
			utils.PrintInfoln("No intents found... Try starting one with 'mindloop intent start <name>'")
			ac.Logger.Info().Msg("No intents found. Prompting user to start a new intent.")
			return
		}

		views := []models.IntentView{}
		for _, i := range intents {
			views = append(views, models.ToIntentView(i))
		}
		utils.PrintTable(views)
		ac.Logger.Info().Msgf("Listed %d intents successfully.", len(intents))
	},
}

// current intent subcommand
var intentCurrentCmd = &cobra.Command{
	Use:     "current",
	Short:   "Show current active intents",
	Example: `mindloop intent current`,
	Run: func(cmd *cobra.Command, args []string) {
		intents, err := intentService.ListActiveIntents()
		if err != nil {
			utils.PrintErrorln("Error fetching active intents:", err)
			ac.Logger.Error().Msgf("Error fetching active intents: %v", err)
			utils.PrintInfoln("Please check your database connection or try again later.")
			return
		}
		if len(intents) == 0 {
			utils.PrintInfoln("No active intents found. To get all intents, use 'mindloop intent list'")
			ac.Logger.Info().Msg("No active intents found. Prompting user to list all intents.")
			return
		}

		views := []models.IntentView{}
		for _, i := range intents {
			views = append(views, models.ToIntentView(i))
		}
		utils.PrintTable(views)
		ac.Logger.Info().Msgf("Listed %d active intents successfully.", len(intents))
	},
}

// end intent subcommand
var intentEndCmd = &cobra.Command{
	Use:     "end",
	Short:   "End intent",
	Example: `mindloop intent end 10`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			utils.PrintWarnln("Please provide the intent ID to end.")
			ac.Logger.Warn().Msg("No intent ID provided for ending intent.")
			return
		}

		uc := config.GetUserConfig()

		intent, milestoneReached, err := intentService.EndIntent(args[0], uc.PointsConfig.Intent)
		if err != nil {
			utils.PrintErrorln("Error ending intent:", err)
			ac.Logger.Error().Msgf("Error ending intent with ID %s: %v", args[0], err)
			return
		}

		utils.PrintSuccessf("Intent '%s' ended successfully! (+%d pts) 🎉\n", intent.Name, uc.PointsConfig.Intent)
		if milestoneReached {
			utils.PrintRocketln("🏆 MILESTONE REACHED! You're on fire! 🏆")
		}
		ac.Logger.Info().Msgf("Intent '%s' ended successfully!", intent.Name)
		intentView := models.ToIntentView(*intent)
		utils.PrintTable([]models.IntentView{intentView})
	},
}

func init() {
	rootCmd.AddCommand(intentCmd)
	intentCmd.AddCommand(intentStartCmd)
	intentCmd.AddCommand(intentDueCmd)
	intentCmd.AddCommand(intentListCmd)
	intentCmd.AddCommand(intentCurrentCmd)
	intentCmd.AddCommand(intentEndCmd)

	intentStartCmd.Flags().String("due", "", "Due date (YYYY-MM-DD or natural language like 'tomorrow')")
	intentDueCmd.Flags().Bool("clear", false, "Clear the due date")
}
