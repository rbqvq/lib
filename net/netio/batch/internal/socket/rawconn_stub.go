//go:build !(aix || darwin || linux || netbsd)

package socket

func (c *Conn) init() (ret error) {
	return nil
}
