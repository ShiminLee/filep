package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/onozaty/filep/split/splitter"
	"github.com/spf13/cobra"
)

func newSplitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "split",
		Short: "Split files into numbered parts",
		RunE: func(cmd *cobra.Command, args []string) error {
			flags := cmd.Flags()
			input, _ := flags.GetString("input")
			output, _ := flags.GetString("output")
			recursive, _ := flags.GetBool("recursive")
			encoding, _ := flags.GetString("encoding")
			unit, number, err := getFlagCountingTypeWithNumber(flags)
			if err != nil {
				return err
			}

			var s *splitter.Splitter
			switch unit {
			case Bytes:
				s, err = splitter.NewByteSplitter(number)
			case Chars:
				s, err = splitter.NewCharSplitter(number, encoding)
			case Lines:
				s, err = splitter.NewLineSplitter(number, encoding)
			}
			if err != nil {
				return err
			}

			cmd.SilenceUsage = true
			if err := validateSplitOutput(input, output, recursive); err != nil {
				return err
			}
			return handle(input, output, s.Split, recursive)
		},
	}

	cmd.Flags().StringP("input", "i", "", "Input file/dir path.")
	cmd.MarkFlagRequired("input")
	cmd.Flags().StringP("output", "o", "", "Output file prefix or directory.")
	cmd.MarkFlagRequired("output")
	cmd.Flags().Int64P("byte", "b", 0, "Bytes per part.")
	cmd.Flags().Int64P("char", "c", 0, "Characters per part.")
	cmd.Flags().Int64P("line", "l", 0, "Lines per part.")
	cmd.Flags().Bool("recursive", false, "Recursively traverse the input dir.")
	cmd.Flags().String("encoding", "UTF-8", "Encoding.")
	return cmd
}

func validateSplitOutput(input, output string, recursive bool) error {
	if output == "" {
		return fmt.Errorf("output must not be empty")
	}
	src, err := os.Stat(input)
	if err != nil || !src.IsDir() {
		return err
	}

	dest, err := os.Stat(output)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if dest != nil && !dest.IsDir() {
		return fmt.Errorf("output must be a directory: %s", output)
	}
	if !recursive || (dest != nil && os.SameFile(src, dest)) {
		return nil
	}

	// handleFiles takes a snapshot in each directory. A child output
	// directory can therefore feed newly written parts back into the walk.
	if dest == nil {
		output = filepath.Dir(filepath.Clean(output))
	}
	dir, err := filepath.Abs(output)
	if err != nil {
		return err
	}
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	for {
		info, err := os.Stat(dir)
		if err != nil {
			return err
		}
		if os.SameFile(src, info) {
			return fmt.Errorf("recursive output must not be inside the input directory")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}
