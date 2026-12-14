package rand

import (
	"io"

	"gitlab.com/CoiaPrant/lib/sys"
)

const reseedInterval = 1 << 24

var Reader io.Reader = New()

func New() io.Reader {
	if sys.HasAESHardwareSupport() {
		return NewAES()
	}

	return NewChacha8()
}
