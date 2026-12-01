package lib

import "github.com/ak47less/step1go/lite2/core"

////////////////////////////////////////////////////////////////////////////////

type Session interface {
	GetSessionContext() *SessionContext

	GetMainSection() *Section
}

////////////////////////////////////////////////////////////////////////////////

type SessionContext struct {
	AC *ApplicationContext

	Session Session

	FPS core.FPS

	MainSection *Section

	Sections SectionManager
}

////////////////////////////////////////////////////////////////////////////////

type DefaultSession struct {
	context *SessionContext
}

// GetMainSection implements [Session].
func (inst *DefaultSession) GetMainSection() *Section {

	ctx := inst.context
	se := ctx.MainSection

	if se == nil {
		se = ctx.Sections.GetMain()
		ctx.MainSection = se
	}

	if se == nil {
		panic("MainSection is nil")
	}

	return se
}

// GetSessionContext implements [Session].
func (inst *DefaultSession) GetSessionContext() *SessionContext {
	return inst.context
}

// GetLifeCycle implements [Life].
func (inst *DefaultSession) GetLifeCycle() *LifeCycle {
	lc := &LifeCycle{
		OnInit: inst.onInit,
	}
	return lc
}

func (inst *DefaultSession) onInit(ac *ApplicationContext) error {

	sc := ac.SessionContext

	sc.Session = inst
	ac.Session = inst
	inst.context = sc

	return nil
}

func (inst *DefaultSession) _impl() (Session, Life) {
	return inst, inst
}

////////////////////////////////////////////////////////////////////////////////
// EOF
