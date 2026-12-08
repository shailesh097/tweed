package steps

import (
	"context"
	"fmt"

	"github.com/shailesh097/tweed/internal/config"
	"github.com/shailesh097/tweed/internal/runner"
	"github.com/shailesh097/tweed/internal/ui"
)

// Summary counts what happened during an apply.
type Summary struct {
	Applied, Skipped, Failed int
	// Unchecked counts steps whose Check returned an error, so their state is
	// unknown. They are still applied (or, in dry-run, shown as would-change).
	Unchecked int
	// Warnings counts problems reported by steps that applied successfully
	// e.g. packages dnf skipped as unavailable.
	Warnings int
}

// String formats the summary for the end-of-run report.
func (s Summary) String() string {
	out := fmt.Sprintf("%d applied, %d already done, %d failed", s.Applied, s.Skipped, s.Failed)
	if s.Unchecked > 0 {
		out += fmt.Sprintf(", %d could not be checked", s.Unchecked)
	}
	if s.Warnings > 0 {
		out += fmt.Sprintf(", %d warning(s)", s.Warnings)
	}
	return out
}

// Options controls Execute.
type Options struct {
	KeepGoing bool            // continue after a failed step instead of stopping
	NoUpgrade bool            // leave out upgrade steps (apply --no-upgrade)
	Skip      map[string]bool // skip a step
}

// Execute runs the steps of each named module in order.
func Execute(ctx context.Context, cfg *config.Config, modules []string, r runner.Runner, log *ui.Logger, opt Options) (Summary, error) {
	var sum Summary
	var firstErr error
	for _, name := range modules {
		log.Header("module %s", name)
		for _, st := range FromModule(cfg.Modules[name]) {
			if err := ctx.Err(); err != nil {
				return sum, err
			}
			if _, ok := st.(*upgradeStep); ok && opt.NoUpgrade {
				log.Skip("%s (skipped: --no-upgrade)", st.Describe())
				continue
			}
			if t := TypeOf(st); opt.Skip[t] {
				log.Skip("%s (skipped: --skip %s)", st.Describe(), t)
				continue
			}
			done, err := st.Check(ctx, r)
			if err != nil {
				sum.Unchecked++
				warnCheckFailed(log, st, err, r.DryRun())
			}
			if done {
				sum.Skipped++
				log.Skip("%s (already done)", st.Describe())
				continue
			}
			log.Info("%s", st.Describe())
			if err := st.Apply(ctx, r); err != nil {
				sum.Failed++
				log.Error("%s: %v", st.Describe(), err)
				if firstErr == nil {
					firstErr = fmt.Errorf("module %s: %s: %w", name, st.Describe(), err)
				}
				if !opt.KeepGoing {
					return sum, firstErr
				}
				continue
			}
			sum.Applied++
			if !r.DryRun() {
				log.Success("%s", st.Describe())
				if w, ok := st.(Warner); ok {
					for _, msg := range w.Warnings() {
						sum.Warnings++
						log.Warn("%s: %s", st.Describe(), msg)
					}
				}
			}
		}
	}
	return sum, firstErr
}

// warnCheckFailed reports a Check error. In dry-run nothing earlier in the
// run was really applied, so a check can fail just because it depends on an
// earlier step (e.g. flatpak not installed yet); the hint says so.
func warnCheckFailed(log *ui.Logger, st Step, err error, dry bool) {
	if dry {
		log.Warn("%s: could not check state (%v); if an earlier step installs what this needs, a real run will be fine", st.Describe(), err)
		return
	}
	log.Warn("%s: could not check state (%v); applying anyway", st.Describe(), err)
}
