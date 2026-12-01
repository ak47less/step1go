package lib

import (
	"fmt"
	"math"

	"github.com/ak47less/step1go/lite2/core"
)

////////////////////////////////////////////////////////////////////////////////

// 表示作品(文档)的一个段落
type Section struct {

	// 该段落专属的时间线, (parent@document)
	Timeline Timeline

	// 调
	Tone ToneNumber

	// 调式
	Scale ScaleMode

	// 速度, (min=10, max=1000)
	BPM core.BPM

	// 节奏
	Tempo core.Tempo

	// 每一拍包含几步,  (min=1, max=32)
	SPB core.StepsPerBeat

	// 每一拍的时长,  (min=0.001, max=60)
	UnitBeatLength TimeLength

	// 这个段落的长度, 单位是拍子 (length in beats),  (min=1, max=100000)
	Length uint
}

func (inst *Section) Normalize() (*Section, error) {

	src := inst
	dst := new(Section)
	var normalizer innerSectionNormalizer

	if src == nil {
		src = dst
	}

	err := normalizer.normalize(src, dst)
	if err != nil {
		return nil, err
	}

	return dst, nil
}

////////////////////////////////////////////////////////////////////////////////

type SectionSlice []*Section

func (ss SectionSlice) Count() uint {
	cnt := len(ss)
	return uint(cnt)
}

////////////////////////////////////////////////////////////////////////////////

type SectionManager interface {

	// 列出所有的段落
	ListAll() SectionSlice

	// 标准化所有的段落
	Normalize() error

	// 获取主段
	GetMain() *Section
}

////////////////////////////////////////////////////////////////////////////////

type innerSectionManager struct {
	ac *ApplicationContext

	items SectionSlice
}

// GetMain implements [SectionManager].
func (inst *innerSectionManager) GetMain() *Section {

	all := inst.items
	count := all.Count()
	var m *Section

	if count > 0 {
		m = all[0]
	}

	if m == nil {
		m = inst.innerNewSection()
		if count > 0 {
			all[0] = m
		} else {
			all = append(all, m)
		}
		inst.items = all
	}

	return m
}

// GetLifeCycle implements [Life].
func (inst *innerSectionManager) GetLifeCycle() *LifeCycle {
	return &LifeCycle{
		OnInit:   inst.innerOnInit,
		OnCreate: inst.innerOnCreate,
	}
}

// ListAll implements [SectionManager].
func (inst *innerSectionManager) ListAll() SectionSlice {
	return inst.items
}

func (inst *innerSectionManager) innerGetParentTimeline() *Timeline {
	tls := &inst.ac.EngineContext.Timelines
	return tls.Document
}

// Normalize implements [SectionManager].
func (inst *innerSectionManager) Normalize() error {

	inst.GetMain()

	src := inst.ListAll()
	dst := make(SectionSlice, 0)
	parentline := inst.innerGetParentTimeline()
	var sum_time Seconds = 0

	for _, section := range src {
		if section == nil {
			continue
		}

		section.Timeline.Parent = parentline
		section.Timeline.Type = core.TimelineTypeSection
		section.Timeline.Name = "@section"

		se2, err := section.Normalize()
		if err != nil {
			return err
		}

		se2.Timeline.Offset = sum_time
		sum_time += Seconds(se2.Timeline.Length)

		dst = append(dst, se2)
	}

	inst.items = dst
	return nil
}

func (inst *innerSectionManager) innerOnInit(ac *ApplicationContext) error {

	ac.Sections = inst
	ac.SessionContext.Sections = inst

	inst.ac = ac

	return nil
}

func (inst *innerSectionManager) innerNewSection() *Section {

	se := new(Section)
	parentline := inst.innerGetParentTimeline()

	se.Timeline.Parent = parentline
	se.Timeline.Type = core.TimelineTypeSection
	se.Timeline.Name = "@section"
	se.BPM = 90

	se2, err := se.Normalize()
	if err == nil && se2 != nil {
		se = se2
	}

	return se
}

func (inst *innerSectionManager) innerOnCreate() error {

	inst.GetMain()

	return nil
}

func (inst *innerSectionManager) _impl() (SectionManager, Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////

type innerSectionNormalizer struct {
}

func (inst *innerSectionNormalizer) normalize(src, dst *Section) error {

	if src == nil {
		return fmt.Errorf("source section is nil")
	}
	if dst == nil {
		return fmt.Errorf("destination section is nil")
	}

	*dst = *src

	if dst.Scale == "" {
		dst.Scale = "major"
	}
	if dst.Tempo.Upper < 1 || dst.Tempo.Lower < 1 {
		dst.Tempo.Upper = 4
		dst.Tempo.Lower = 4
	}
	dst.Tone = dst.Tone.Normalize()

	const (
		minBPM            = core.BPM(10)
		maxBPM            = core.BPM(1000)
		minSPB            = core.StepsPerBeat(1)
		maxSPB            = core.StepsPerBeat(32)
		minUnitBeatLength = TimeLength(0.001)
		maxUnitBeatLength = TimeLength(60)
		minLength         = uint(1)
		maxLength         = uint(100000)
	)

	if math.IsNaN(float64(dst.BPM)) {
		dst.BPM = minBPM
	} else if dst.BPM < minBPM {
		dst.BPM = minBPM
	} else if dst.BPM > maxBPM {
		dst.BPM = maxBPM
	}

	if dst.SPB < minSPB {
		dst.SPB = minSPB
	} else if dst.SPB > maxSPB {
		dst.SPB = maxSPB
	}

	dst.UnitBeatLength = 60.0 / TimeLength(dst.BPM)

	if math.IsNaN(float64(dst.UnitBeatLength)) {
		dst.UnitBeatLength = minUnitBeatLength
	} else if dst.UnitBeatLength < minUnitBeatLength {
		dst.UnitBeatLength = minUnitBeatLength
	} else if dst.UnitBeatLength > maxUnitBeatLength {
		dst.UnitBeatLength = maxUnitBeatLength
	}

	if dst.Length < minLength {
		dst.Length = minLength
	} else if dst.Length > maxLength {
		dst.Length = maxLength
	}

	if dst.Timeline.Type == core.TimelineTypeMin {
		dst.Timeline.Type = core.TimelineTypeSection
	}
	if dst.Timeline.Name == "" {
		dst.Timeline.Name = "@section"
	}
	dst.Timeline.Length = dst.UnitBeatLength * TimeLength(dst.Length)

	return nil
}

////////////////////////////////////////////////////////////////////////////////

func NewSectionManager() SectionManager {
	sm := new(innerSectionManager)
	return sm
}

////////////////////////////////////////////////////////////////////////////////
// EOF
