package lib

import (
	"fmt"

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

	// 速度
	BPM core.BPM

	// 节奏
	Tempo core.Tempo

	// 每一拍包含几步
	SPB core.StepsPerBeat

	// 每一拍的时长
	UnitBeatLength TimeLength

	// 这个段落的长度, 单位是拍子 (length in beats)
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

		m = new(Section)
		m2, err := m.Normalize()
		if err == nil && m2 != nil {
			m = m2
		}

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

// Normalize implements [SectionManager].
func (inst *innerSectionManager) Normalize() error {

	inst.GetMain()

	panic("unimplemented")
}

func (inst *innerSectionManager) innerOnInit(ac *ApplicationContext) error {

	ac.Sections = inst
	ac.SessionContext.Sections = inst

	inst.ac = ac

	return nil
}

func (inst *innerSectionManager) innerOnCreate() error {
	return nil
}

func (inst *innerSectionManager) _impl() (SectionManager, Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////

type innerSectionNormalizer struct {
}

func (inst *innerSectionNormalizer) normalize(src, dst *Section) error {

	return fmt.Errorf(" todo: no impl")
}

////////////////////////////////////////////////////////////////////////////////
// EOF
