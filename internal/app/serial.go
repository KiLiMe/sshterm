// serial.go opens a device on this machine: a terminal on the wire, with no
// protocol above the bytes. It is the third kind of session beside SSH and
// telnet, and the only one that needs neither a network nor an account.
package app

import (
	"go.bug.st/serial"

	"github.com/egoist/mygo/plugins/terminal"

	"sshterm/internal/session"
)

// dialSerial opens the device: eight data bits, no parity, one stop bit,
// which is what a terminal is on a serial line.
func dialSerial(device string, baud int) (serial.Port, error) {
	return serial.Open(device, &serial.Mode{
		BaudRate: baud,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	})
}

// connectSerial opens a tab on a device. The port is read and written as it
// is: the terminal does the rest.
func (a *App) connectSerial(h host, pane string) {
	go func() {
		port, err := dialSerial(h.Serial, h.BaudRate())
		a.Do(func() {
			s := &session.Session{Host: h, Pane: pane}
			if err != nil {
				a.start(s, terminal.Options{Conn: errorConn(err)})
				return
			}
			s.Conn = port
			a.start(s, terminal.Options{Conn: port})
		})
	}()
}
