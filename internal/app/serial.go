// serial.go opens a device on this machine: a terminal on the wire, with no
// protocol above the bytes. It is the third kind of session beside SSH and
// telnet, and the only one that needs neither a network nor an account.
package app

import (
	"io"

	"go.bug.st/serial"
)

// dialSerial opens the device with the framing the host asked for, eight
// data bits, no parity and one stop bit when it says nothing, which is what
// a terminal is on a serial line. A terminal program has no flow control to
// offer: the library's Mode has none.
func dialSerial(h host) (serial.Port, error) {
	return serial.Open(h.Serial, &serial.Mode{
		BaudRate: h.BaudRate(),
		DataBits: h.SerialDataBits(),
		Parity:   parityOf(h.SerialParityName()),
		StopBits: stopBitsOf(h.SerialStopName()),
	})
}

// parityOf names the parity check the library knows the checks by.
func parityOf(name string) serial.Parity {
	switch name {
	case "Odd":
		return serial.OddParity
	case "Even":
		return serial.EvenParity
	case "Mark":
		return serial.MarkParity
	case "Space":
		return serial.SpaceParity
	}
	return serial.NoParity
}

// stopBitsOf names the stop bits the library knows by.
func stopBitsOf(name string) serial.StopBits {
	switch name {
	case "1.5":
		return serial.OnePointFiveStopBits
	case "2":
		return serial.TwoStopBits
	}
	return serial.OneStopBit
}

// connectSerial opens a tab on a device. The port is read and written as it
// is: the terminal does the rest.
func (a *App) connectSerial(h host, pane string) {
	a.connectAsync(h, pane, func() (io.ReadWriteCloser, error) {
		return dialSerial(h)
	})
}
