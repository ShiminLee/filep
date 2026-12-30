package cmd

import (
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
