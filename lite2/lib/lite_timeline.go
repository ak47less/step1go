package lib

import (
	"fmt"

	"github.com/ak47less/step1go/lite2/core"
)

////////////////////////////////////////////////////////////////////////////////

type StepTimeline struct {
	Timeline
}

func (inst *StepTimeline) Init(tl *Timeline) error {

	if inst == nil {
		return fmt.Errorf("instance of StepTimeline is nil")
	}

	if tl == nil {
		return fmt.Errorf("param: timeline is nil")
	}

	if tl.Type != core.TimelineTypeStep {
		return fmt.Errorf("the timeline-type is not 'step'")
	}

	inst.Timeline = *tl
	return nil
}

func (inst *StepTimeline) ToStep(pos1 AbsolutePosition) StepPosition {

	if inst == nil {
		return 0
	}

	var pos2 RelativePosition
	pos1.Relative(&inst.Timeline, &pos2)

	one := inst.Length // 每一步的长度
	sec := pos2.Pos    // 在时间线上的位置
	const min = 0.001

	if one < min {
		one = min
	}

	n := float64(sec) / float64(one)
	return StepPosition(n)
}

////////////////////////////////////////////////////////////////////////////////

type FrameTimeline struct {
	Timeline
}

func (inst *FrameTimeline) Init(tl *Timeline) error {

	if inst == nil {
		return fmt.Errorf("instance of FrameTimeline is nil")
	}

	if tl == nil {
		return fmt.Errorf("param: timeline is nil")
	}

	if tl.Type != core.TimelineTypeFrame {
		return fmt.Errorf("the timeline-type is not 'frame'")
	}

	inst.Timeline = *tl
	return nil
}

func (inst *FrameTimeline) ToFrame(pos1 AbsolutePosition) FrameIndex {

	if inst == nil {
		return 0
	}

	var pos2 RelativePosition
	pos1.Relative(&inst.Timeline, &pos2)

	one := inst.Length // 每一帧的长度
	sec := pos2.Pos    // 在时间线上的位置
	const min = 0.001

	if one < min {
		one = min
	}

	n := float64(sec) / float64(one)
	return FrameIndex(n)
}

////////////////////////////////////////////////////////////////////////////////
