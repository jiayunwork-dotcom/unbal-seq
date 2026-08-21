package phasor

import (
	"encoding/json"
	"fmt"
)

type Triplet struct {
	A *Phasor `json:"a"`
	B *Phasor `json:"b"`
	C *Phasor `json:"c"`
}

type TripletDTO struct {
	A DTO `json:"a"`
	B DTO `json:"b"`
	C DTO `json:"c"`
}

type DTO struct {
	Mag    float64 `json:"mag"`
	AngDeg float64 `json:"ang_deg"`
}

func (d DTO) Phasor() (Phasor, error) {
	return NewPolar(d.Mag, d.AngDeg)
}

func (d DTO) String() string {
	return fmt.Sprintf("%g∠%g°", d.Mag, d.AngDeg)
}

func DTOFromPhasor(p Phasor) DTO {
	return DTO{Mag: p.Mag(), AngDeg: p.AngDeg()}
}

func DTOsFromPhasors(ps [3]Phasor) [3]DTO {
	return [3]DTO{DTOFromPhasor(ps[0]), DTOFromPhasor(ps[1]), DTOFromPhasor(ps[2])}
}

func (d DTO) Validate() error {
	return ValidatePolar(d.Mag, d.AngDeg)
}

func (t Triplet) Validate() error {
	if t.A == nil || t.B == nil || t.C == nil {
		return ErrMissingPhase
	}
	if err := ValidatePhasor(*t.A); err != nil {
		return fmt.Errorf("phase a: %w", err)
	}
	if err := ValidatePhasor(*t.B); err != nil {
		return fmt.Errorf("phase b: %w", err)
	}
	if err := ValidatePhasor(*t.C); err != nil {
		return fmt.Errorf("phase c: %w", err)
	}
	return nil
}

func (t Triplet) Phasors() ([3]Phasor, error) {
	if err := t.Validate(); err != nil {
		return [3]Phasor{}, err
	}
	return [3]Phasor{*t.A, *t.B, *t.C}, nil
}

func NewTriplet(a, b, c Phasor) Triplet {
	pa, pb, pc := a, b, c
	return Triplet{A: &pa, B: &pb, C: &pc}
}

func (t Triplet) DTO() TripletDTO {
	pa, _ := t.Phasors()
	return TripletDTO{
		A: phasorDTO(pa[0]),
		B: phasorDTO(pa[1]),
		C: phasorDTO(pa[2]),
	}
}

func phasorDTO(p Phasor) DTO {
	return DTO{Mag: p.Mag(), AngDeg: p.AngDeg()}
}

func (p Phasor) MarshalJSON() ([]byte, error) {
	return json.Marshal(phasorDTO(p))
}

func (p *Phasor) UnmarshalJSON(data []byte) error {
	var dto struct {
		Mag    *float64 `json:"mag"`
		AngDeg *float64 `json:"ang_deg"`
	}
	if err := json.Unmarshal(data, &dto); err != nil {
		return err
	}
	if dto.Mag == nil {
		return fmt.Errorf("%w: mag", ErrMissingField)
	}
	if dto.AngDeg == nil {
		return fmt.Errorf("%w: ang_deg", ErrMissingField)
	}
	if *dto.Mag < 0 {
		return ErrNonPositiveMagnitude
	}
	if err := ValidateFinite(*dto.Mag, *dto.AngDeg); err != nil {
		return err
	}
	*p = NewPolarUnchecked(*dto.Mag, *dto.AngDeg)
	return nil
}
