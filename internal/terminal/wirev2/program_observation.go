package wirev2

// ProgramObservation is bounded native evidence, separate from screen pixels.
// State/source/kind are finite protocol enums. Available=false means no native
// observation contract, never idle. It supplies no input/approval authority.
type ProgramObservation struct {
	Output, Bell, Revision, Occurrence uint64
	OutputAgeMillis                    uint64
	State, Source, Kind                uint8
	Incomplete, Available              bool
}

func (p *viewPlan) program(data []byte) error {
	present := 0
	for i := fOutputSeq; i <= fOutputAge; i++ {
		if p.fields[i].end != 0 {
			present++
		}
	}
	if present == 0 {
		return nil
	}
	if present != 9 {
		return viewError("program-partial")
	}
	var values [7]uint64
	for i := range values {
		max := ^uint64(0)
		if i == 4 {
			max = 6
		}
		if i == 5 || i == 6 {
			max = 3
		}
		value, e := viewUint(data, p.fields[fOutputSeq+i], max)
		if e != nil {
			return e
		}
		values[i] = value
	}
	incomplete, e := viewBool(data, p.fields[fProgramIncomplete])
	if e != nil {
		return e
	}
	age, e := viewUint(data, p.fields[fOutputAge], ^uint64(0))
	if e != nil {
		return e
	}
	v := [9]uint64{values[0], values[1], values[2], values[3], values[4], values[5], values[6], 0, age}
	if incomplete {
		v[7] = 1
	}
	o, e := ProgramObservationValues(v)
	if e != nil {
		return e
	}

	p.header.Program = o
	return nil
}

// ProgramObservationValues validates the same finite record on stream and
// read-only background paths. No string can become a terminal target or key.
func ProgramObservationValues(v [9]uint64) (ProgramObservation, error) {
	if v[4] > 6 || v[5] > 3 || v[6] > 3 || v[7] > 1 {
		return ProgramObservation{}, viewError("program-state")
	}
	o := ProgramObservation{Output: v[0], Bell: v[1], Revision: v[2], Occurrence: v[3], State: uint8(v[4]), Source: uint8(v[5]), Kind: uint8(v[6]), Incomplete: v[7] != 0, OutputAgeMillis: v[8], Available: true}
	if (o.State == 0 && (o.Source != 0 || o.Occurrence != 0 || o.Kind != 0)) || (o.State != 0 && (o.Source == 0 || o.Occurrence == 0)) || o.Occurrence > o.Revision || (o.Kind != 0 && o.State != 3) || (o.Source == 1 && o.State > 2) || (o.State == 6 && o.Source != 2) {
		return ProgramObservation{}, viewError("program-state")
	}
	return o, nil
}
