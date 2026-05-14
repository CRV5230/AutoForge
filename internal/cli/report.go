package cli

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/autoforge/autoforge/internal/verify"
	"github.com/autoforge/autoforge/pkg/types"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func buildCLIGateReportEnvelope(cmd *cobra.Command, report *types.GateReport, machineState string) (*types.GateReportEnvelope, error) {
	reportID, err := generateCLIReportID()
	if err != nil {
		return nil, err
	}
	if machineState == "" {
		machineState = "UNKNOWN"
	}
	return verify.BuildGateReportEnvelope(report, verify.ReportMetadata{
		ReportID:            reportID,
		MachineState:        machineState,
		Timestamp:           time.Now().UTC(),
		SourceEvidencePaths: collectGateEvidencePaths(report),
		Invocation:          buildGateInvocation(cmd),
	})
}

func writeGateReportEnvelope(path string, envelope *types.GateReportEnvelope) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("create report directory: %w", err)
	}
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report file: %w", err)
	}
	defer f.Close()
	return encodeGateReportEnvelope(f, envelope)
}

func encodeGateReportEnvelope(w io.Writer, envelope *types.GateReportEnvelope) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(envelope)
}

func collectGateEvidencePaths(report *types.GateReport) []string {
	if report == nil {
		return nil
	}
	paths := make([]string, 0, len(report.HardBlocks))
	for _, hb := range report.HardBlocks {
		if hb.Evidence != "" {
			paths = append(paths, hb.Evidence)
		}
	}
	return paths
}

func buildGateInvocation(cmd *cobra.Command) types.GateInvocation {
	inv := types.GateInvocation{
		Command:  commandName(cmd),
		Args:     commandArgs(cmd),
		FlagArgs: commandFlagArgs(cmd),
		CWD:      commandCWD(),
	}
	inv.ProjectRoot = commandProjectRoot(cmd)
	inv.ReportPath = commandFlagString(cmd, "report")
	inv.JSONOutput = commandFlagBool(cmd, "json")
	return inv
}

func commandName(cmd *cobra.Command) string {
	if cmd == nil {
		return "unknown"
	}
	if path := cmd.CommandPath(); path != "" {
		return path
	}
	if cmd.Name() != "" {
		return cmd.Name()
	}
	return "unknown"
}

func commandArgs(cmd *cobra.Command) []string {
	if cmd == nil {
		return nil
	}
	return append([]string(nil), cmd.Flags().Args()...)
}

func commandFlagArgs(cmd *cobra.Command) []string {
	if cmd == nil {
		return nil
	}
	seen := map[string]bool{}
	var args []string
	addChanged := func(flag *pflag.Flag) {
		if flag == nil || !flag.Changed || seen[flag.Name] {
			return
		}
		seen[flag.Name] = true
		name := "--" + flag.Name
		if flag.Value.Type() == "bool" {
			args = append(args, name)
			return
		}
		args = append(args, name, flag.Value.String())
	}
	cmd.LocalFlags().VisitAll(addChanged)
	cmd.InheritedFlags().VisitAll(addChanged)
	cmd.PersistentFlags().VisitAll(addChanged)
	if root := cmd.Root(); root != nil && root != cmd {
		root.PersistentFlags().VisitAll(addChanged)
	}
	return args
}

func commandCWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	return cwd
}

func commandProjectRoot(cmd *cobra.Command) string {
	dir := commandFlagString(cmd, "dir")
	if strings.TrimSpace(dir) == "" {
		dir = commandCWD()
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return dir
	}
	return abs
}

func commandFlagString(cmd *cobra.Command, name string) string {
	flag := lookupCommandFlag(cmd, name)
	if flag == nil {
		return ""
	}
	return flag.Value.String()
}

func commandFlagBool(cmd *cobra.Command, name string) bool {
	flag := lookupCommandFlag(cmd, name)
	return flag != nil && flag.Value.String() == "true"
}

func lookupCommandFlag(cmd *cobra.Command, name string) *pflag.Flag {
	if cmd == nil {
		return nil
	}
	sets := []*pflag.FlagSet{cmd.Flags(), cmd.LocalFlags(), cmd.InheritedFlags(), cmd.PersistentFlags()}
	if root := cmd.Root(); root != nil {
		sets = append(sets, root.PersistentFlags())
	}
	for _, set := range sets {
		if set == nil {
			continue
		}
		if flag := set.Lookup(name); flag != nil {
			return flag
		}
	}
	return nil
}

func generateCLIReportID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate report id: %w", err)
	}
	return "gate-" + hex.EncodeToString(b), nil
}
