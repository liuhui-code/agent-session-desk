package pet

// These are Win32 values. Keep the placement decision independent of HWND
// creation so the visibility and no-activation contract can run on any host.
const (
	hwndTopmost     = ^uintptr(0)
	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpShowWindow   = 0x0040
	windowExTopmost = 0x00000008
)

type residentLayer struct {
	hidden, repairQueued bool
}

type residentPosition func(insertAfter, flags uintptr) error

func (r *residentLayer) position(reveal bool, apply residentPosition) error {
	if r.hidden && !reveal {
		return nil
	}
	flags := uintptr(swpNoMove | swpNoSize | swpNoActivate)
	if reveal {
		flags |= swpShowWindow
	}
	if err := apply(hwndTopmost, flags); err != nil {
		return err
	}
	r.hidden = false
	return nil
}

func (r *residentLayer) queueRepair(post func() bool) {
	if r.hidden || r.repairQueued {
		return
	}
	r.repairQueued = true
	if !post() {
		r.repairQueued = false
	}
}

func (r *residentLayer) repair(apply residentPosition) {
	if !r.repairQueued {
		return
	}
	defer func() { r.repairQueued = false }()
	// Leave a failed repair for the next event or explicit restore.
	_ = r.position(false, apply)
}
