package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
)

// Review is a short-lived consent snapshot, not authority to skip Apply guards.
type Review struct {
	Tag, Revision, PlanID string
}

func planID(p plan) string {
	b, _ := json.Marshal(p)
	return hashBytes(b)
}

// Review validates a pending program without taking the UI-offline gate or
// modifying metadata. An empty result means no staged candidate.
func (e Engine) Review(ctx context.Context, program string, running Probe) (Review, error) {
	var result Review
	err := e.locked(ctx, func(f *files) error {
		if running.Protocol != 1 || running.Platform != "windows/amd64" || running.Dirty || !digest(running.Revision, 20) {
			return fmt.Errorf("managed clean Windows amd64 build required")
		}
		a, err := f.installation()
		if err != nil {
			return err
		}
		self, e1 := os.Stat(program)
		active, e2 := f.root.Stat(a.entry)
		if e1 != nil || e2 != nil || !os.SameFile(self, active) {
			return fmt.Errorf("running program is not the current installation entrypoint")
		}
		if err = noIntent(f); err != nil {
			return err
		}
		if err = f.runtime(running.Compatibility); err != nil {
			return err
		}
		if _, err = f.root.Lstat(work + "/pending.json"); os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		p, err := f.pending()
		if err != nil {
			return err
		}
		if p.Base != hashBytes(a.raw) || !reflect.DeepEqual(p.Contract.Compatibility, running.Compatibility) {
			return fmt.Errorf("installation or state formats changed; no restart update")
		}
		h, err := f.hash(work + "/candidate.exe")
		if err != nil || h != p.Contract.SHA256 {
			return fmt.Errorf("staged program hash changed")
		}
		if e.Probe == nil {
			return fmt.Errorf("candidate verification unavailable")
		}
		next, err := e.Probe(ctx, filepath.Join(f.path, work, "candidate.exe"))
		if err != nil {
			return fmt.Errorf("candidate probe unavailable")
		}
		if err = p.Contract.Accept(next); err != nil {
			return err
		}
		result = Review{p.Contract.Tag, p.Contract.Revision, planID(p)}
		return nil
	})
	return result, err
}

// ApplyReviewed refuses another client's replacement of the consented plan.
func (e Engine) ApplyReviewed(ctx context.Context, id string) (Receipt, error) {
	if !digest(id, 32) {
		return Receipt{}, fmt.Errorf("verified update review required")
	}
	e.expectedPlan = id
	return e.Apply(ctx)
}
