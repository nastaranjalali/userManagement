package commands

func init() {
	rootCmd.AddCommand(NewSeedCmd())
	// Add more commands here, e.g.:
	// rootCmd.AddCommand(command.NewMigrateCmd())
}
