package lib

import "fmt"

////////////////////////////////////////////////////////////////////////////////

type CubeConfig struct {
	BankListCapacity uint
	BankListLength   uint

	StepListCapacity uint
	StepListLength   uint

	TrackListCapacity uint
	TrackListLength   uint
}

////////////////////////////////////////////////////////////////////////////////

type Cube struct {

	// CurrentStepIndex  StepIndex

	CurrentBank      *Bank
	CurrentBankIndex BankIndex

	CurrentTrack      *Track
	CurrentTrackIndex TrackIndex

	Cells   CellManager
	Buffers CubeBuffers

	Banks  BankSlice
	Steps  StepSlice
	Tracks TrackSlice
}

func (inst *Cube) Init(cfg *CubeConfig) error {

	b := &inst.Buffers
	bank_cap := cfg.BankListCapacity
	step_cap := cfg.StepListCapacity
	track_cap := cfg.TrackListCapacity

	// init banks

	banks := b.BankBuffer.Init(bank_cap)

	// init steps

	steps := b.StepBuffer.Init(step_cap)

	// init tracks

	tracks := b.TrackBuffer.Init(track_cap)

	// init cells

	cm, err := NewCellManager(inst, cfg)
	if err != nil {
		return err
	}

	// bind

	err = inst.innerBindCells(cm, banks, steps, tracks)
	if err != nil {
		return err
	}

	// save

	b.BankBuffer = banks
	b.StepBuffer = steps
	b.TrackBuffer = tracks

	inst.Cells = cm
	inst.Banks = banks.Slice(cfg.BankListLength)
	inst.Steps = steps.Slice(cfg.StepListLength)
	inst.Tracks = tracks.Slice(cfg.TrackListLength)

	return nil
}

func (inst *Cube) innerBindCells(cells CellManager, banks BankArray, steps StepArray, tracks TrackArray) error {

	count_banks := banks.Capacity()
	count_steps := steps.Capacity()
	count_tracks := tracks.Capacity()
	var coo CellCoordinate

	for ibank := uint(0); ibank < count_banks; ibank++ {

		bank := banks[ibank]
		bank.Cube = inst

		for istep := uint(0); istep < count_steps; istep++ {

			step := steps[istep]
			step.Cube = inst

			for itrack := uint(0); itrack < count_tracks; itrack++ {

				track := tracks[itrack]
				track.Cube = inst

				coo.BankIndex = BankIndex(ibank)
				coo.StepIndex = StepIndex(istep)
				coo.TrackIndex = TrackIndex(itrack)

				cell, err := cells.GetCell(coo)
				if err != nil {
					return err
				}

				cell.OwnerBank = bank
				cell.OwnerStep = step
				cell.OwnerTrack = track
			}
		}
	}

	return nil
}

func (inst *Cube) GetCurrentBank() (*Bank, error) {

	if inst == nil {
		return nil, fmt.Errorf("instance of Cube is nil")
	}

	bank := inst.CurrentBank
	idx := inst.CurrentBankIndex

	if bank != nil {
		if bank.Index == idx {
			return bank, nil
		}
	}

	// to load by index

	ban2, err := inst.Buffers.BankBuffer.GetBank(int(idx))
	if err != nil {
		return nil, err
	}
	if ban2 == nil {
		return nil, fmt.Errorf("bank is nil")
	}

	inst.CurrentBank = ban2
	inst.CurrentBankIndex = ban2.Index
	return ban2, nil
}

func (inst *Cube) GetCurrentTrack() (*Track, error) {

	if inst == nil {
		return nil, fmt.Errorf("instance of Cube is nil")
	}

	track := inst.CurrentTrack
	idx := inst.CurrentTrackIndex

	if track != nil {
		if track.Index == idx {
			return track, nil
		}
	}

	// to load by index

	tr2, err := inst.Buffers.TrackBuffer.GetTrack(int(idx))
	if err != nil {
		return nil, err
	}
	if tr2 == nil {
		return nil, fmt.Errorf("track is nil")
	}

	inst.CurrentTrack = tr2
	inst.CurrentTrackIndex = tr2.Index
	return tr2, nil
}

////////////////////////////////////////////////////////////////////////////////

type CubeBuffers struct {
	BankBuffer  BankArray
	StepBuffer  StepArray
	TrackBuffer TrackArray
}

////////////////////////////////////////////////////////////////////////////////
// EOF
