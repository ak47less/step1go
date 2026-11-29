package lib

////////////////////////////////////////////////////////////////////////////////

// 表示在一个pattern中的序号
type StepIndex int

// 表示步进计数
type StepCount uint

type Step struct {
	Cube *Cube

	Index StepIndex
}

////////////////////////////////////////////////////////////////////////////////

// 表示在整个时间线上的位置
type StepPosition int

// 取模运算
func (pos StepPosition) Remainder(count StepCount) StepIndex {
	if count < 1 {
		count = 1
	}
	idx := int(pos) % int(count)
	return StepIndex(idx)
}

////////////////////////////////////////////////////////////////////////////////

type StepArray []*Step

func (array StepArray) Init(cap uint) StepArray {

	if array.Capacity() < 1 {
		var i uint
		array = make(StepArray, cap)
		for i = 0; i < cap; i++ {

			item := &Step{
				Index: StepIndex(i),
			}
			array[i] = item
		}
	}

	return array
}

func (array StepArray) Slice(length uint) StepSlice {
	dst := array
	cap := array.Capacity()
	if length <= cap {
		dst = array[0:length]
	}
	return StepSlice(dst)
}

func (array StepArray) Capacity() uint {
	return uint(len(array))
}

////////////////////////////////////////////////////////////////////////////////

type StepSlice []*Step

func (sl StepSlice) Length() uint {
	return uint(len(sl))
}

func (sl StepSlice) GetStep(index StepIndex) *Step {
	cnt := len(sl)
	if 0 <= index && index < StepIndex(cnt) {
		return sl[index]
	}
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// EOF
