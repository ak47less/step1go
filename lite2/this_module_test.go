package lite2

import "testing"

func TestThisModule(t *testing.T) {

	info := GetModule()
	t.Log(info)
}
