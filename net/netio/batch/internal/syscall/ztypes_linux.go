package syscall

import "golang.org/x/sys/unix"

type Mmsghdr unix.Mmsghdr

func (mmsghdr *Mmsghdr) SetLen(length int) {
	mmsghdr.Len = uint32(length)
}
