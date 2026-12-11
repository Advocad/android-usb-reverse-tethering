package manager

import (
	"context"
	"errors"
	"maps"
	"time"
)

// phoneSharing is the format used by settings that predate per-phone USB modes.
type phoneSharing struct {
	Serial          string `json:"serial"`
	RestoreFunction string `json:"restoreFunction"`
}

func (m *Manager) isSharing(serial string) bool {
	_, sharing := m.config.PhoneShares[serial]
	return sharing
}

func (m *Manager) readyForSharing(serial string) bool {
	for _, device := range m.devices {
		if device.Serial == serial && device.State == "device" {
			return true
		}
	}
	return false
}

func (m *Manager) savePhoneShareLocked(serial, restore string, sharing bool) error {
	next := m.config
	next.PhoneShares = make(map[string]string, len(m.config.PhoneShares)+1)
	maps.Copy(next.PhoneShares, m.config.PhoneShares)
	if sharing {
		next.PhoneShares[serial] = restore
	} else {
		delete(next.PhoneShares, serial)
	}
	if err := m.save(next); err != nil {
		return err
	}
	m.config = next
	return nil
}

func usbFunctionApplied(state, function string) bool {
	if function == "" {
		return state == "adb"
	}
	return state == function+",adb" || state == "adb,"+function
}

func restoreUSBFunction(state string) (string, bool) {
	for _, function := range []string{"", "mtp", "ptp", "midi"} {
		if usbFunctionApplied(state, function) {
			return function, true
		}
	}
	return "", false
}

func (m *Manager) UsePhoneInternet(serial string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ctx == nil || m.ctx.Err() != nil || m.closed {
		return errors.New("device manager is unavailable")
	}
	if m.phoneSwitching || m.isSharing(serial) {
		return errors.New("a USB sharing mode is already selected")
	}
	if m.active != nil && m.active.device.Serial != serial {
		return errors.New("select the phone currently connected to USB Relay")
	}
	if !m.readyForSharing(serial) || m.trust(serial).Pin == "" {
		return errors.New("connect a paired phone over USB first")
	}
	m.beginPhoneSharingLocked(serial)
	return nil
}

func (m *Manager) beginPhoneSharingLocked(serial string) {
	m.phoneSwitching = true
	m.phoneSwitchMessage = msgSwitchingToPhoneConnection
	m.shutdown.Add(1)
	go m.startPhoneSharing(serial)
}

func (m *Manager) startPhoneSharing(serial string) {
	defer m.finishPhoneSwitch()
	state, err := m.backend.USBState(m.ctx, serial)
	restore, supported := restoreUSBFunction(state)
	m.mu.Lock()
	if err != nil || !supported {
		message := msgUSBSharingCannotStart
		if m.isSharing(serial) {
			m.sharingMessages[serial] = message
		} else {
			m.message = message
		}
		m.mu.Unlock()
		return
	}
	if err := m.savePhoneShareLocked(serial, restore, true); err != nil {
		message := msgCouldNotSavePreviousUSBMode
		if m.isSharing(serial) {
			m.sharingMessages[serial] = message
		} else {
			m.message = message
		}
		m.mu.Unlock()
		return
	}
	if m.resumeSerial == serial {
		m.resumeSerial = ""
	}
	active := m.active
	if active != nil && active.device.Serial == serial {
		active.cancel()
	} else {
		active = nil
	}
	m.mu.Unlock()
	if active != nil {
		select {
		case <-active.done:
		case <-m.ctx.Done():
			return
		}
	}

	ctx, cancel := context.WithTimeout(m.ctx, 12*time.Second)
	changeUSBFunction(ctx, m.backend, serial, "rndis")
	enabled := waitUSBFunction(ctx, m.backend, serial, "rndis")
	cancel()
	if !enabled {
		if m.restorePhoneUSB(serial, restore) {
			m.endPhoneSharing(serial, active != nil, msgPhoneCouldNotStartSharing)
		} else {
			m.setPhoneSharingStatus(serial, msgReconnectOrTurnOffTethering)
		}
		return
	}

	ctx, cancel = context.WithTimeout(m.ctx, 8*time.Second)
	internet, otherRoute := m.backend.TetherInternet(ctx, serial)
	cancel()
	if internet && otherRoute {
		m.setPhoneSharingStatus(serial, msgPhoneInternetWorksPrefersOther)
	} else if internet {
		m.setPhoneSharingStatus(serial, msgInternetVerifiedThroughPhone)
	} else {
		m.setPhoneSharingStatus(serial, msgUSBSharingOnUnverified)
	}
}

func (m *Manager) UsePCInternet(serial string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ctx == nil || m.ctx.Err() != nil || m.closed {
		return errors.New("device manager is unavailable")
	}
	restore, sharing := m.config.PhoneShares[serial]
	if m.phoneSwitching || !sharing || !m.readyForSharing(serial) {
		return errors.New("select a connected phone that is sharing its internet")
	}
	m.phoneSwitching = true
	m.phoneSwitchMessage = msgRestoringPreviousUSBMode
	m.shutdown.Add(1)
	go func() {
		defer m.finishPhoneSwitch()
		if !m.restorePhoneUSB(serial, restore) {
			m.setPhoneSharingStatus(serial, msgReconnectPhoneTryPCInternet)
			return
		}
		m.endPhoneSharing(serial, true, msgConnectingPhoneToComputer)
	}()
	return nil
}

func (m *Manager) restorePhoneUSB(serial, restore string) bool {
	ctx, cancel := context.WithTimeout(m.ctx, 12*time.Second)
	defer cancel()
	state, err := m.backend.USBState(ctx, serial)
	if err != nil {
		reconnect, stop := context.WithTimeout(ctx, 5*time.Second)
		ready := waitUSBFunction(reconnect, m.backend, serial, "rndis")
		stop()
		if ready {
			state, err = "rndis,adb", nil
		} else {
			state, err = m.backend.USBState(ctx, serial)
		}
	}
	if err != nil {
		return false
	}
	if _, restored := restoreUSBFunction(state); restored {
		return true
	}
	if !usbFunctionApplied(state, "rndis") {
		return false
	}
	changeUSBFunction(ctx, m.backend, serial, restore)
	return waitUSBFunction(ctx, m.backend, serial, restore)
}

func changeUSBFunction(ctx context.Context, backend Backend, serial, function string) {
	request, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	// ADB may report a transport error for a successful USB mode change.
	_ = backend.SetUSBFunction(request, serial, function)
}

func waitUSBFunction(ctx context.Context, backend Backend, serial, function string) bool {
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if state, err := backend.USBState(ctx, serial); err == nil && usbFunctionApplied(state, function) {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
	return false
}

func (m *Manager) setPhoneSharingStatus(serial, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sharingMessages[serial] = message
}

func (m *Manager) finishPhoneSwitch() {
	m.mu.Lock()
	m.phoneSwitching = false
	m.mu.Unlock()
	m.shutdown.Done()
}

func (m *Manager) endPhoneSharing(serial string, resume bool, message string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.clearPhoneSharingLocked(serial, resume, message)
}

func (m *Manager) clearPhoneSharingLocked(serial string, resume bool, message string) {
	if err := m.savePhoneShareLocked(serial, "", false); err != nil {
		m.sharingMessages[serial] = msgUSBModeRestoredNotSaved
		return
	}
	delete(m.sharingMessages, serial)
	if m.active != nil {
		return
	}
	m.state = "disconnected"
	m.message = message
	if resume {
		m.resumeSerial = serial
		m.resumeUntil = time.Now().Add(30 * time.Second)
		delete(m.suppressed, serial)
		delete(m.retry, serial)
	}
}

// A saved mode only applies while its own phone is attached. A phone that was
// sharing can return with Android's default USB function after being unplugged.
func (m *Manager) reconcilePhoneSharing(ctx context.Context, ready map[string]bool) {
	for serial := range m.sharingMessages {
		if !ready[serial] && !m.phoneSwitching {
			delete(m.sharingMessages, serial)
		}
	}
	for serial, restore := range m.config.PhoneShares {
		if m.phoneSwitching || !ready[serial] {
			continue
		}
		message := m.sharingMessages[serial]
		m.mu.Unlock()
		state, err := m.backend.USBState(ctx, serial)
		m.mu.Lock()
		current, saved := m.config.PhoneShares[serial]
		if err != nil || m.phoneSwitching || !saved || current != restore || m.sharingMessages[serial] != message {
			continue
		}
		if usbFunctionApplied(state, "rndis") && message == "" {
			m.sharingMessages[serial] = msgPhoneSharingOverUSB
		}
		if _, restorable := restoreUSBFunction(state); restorable {
			if message != "" {
				// Android ended sharing while the same phone remained attached.
				m.clearPhoneSharingLocked(serial, false, msgUSBSharingEnded)
			} else if m.trust(serial).Pin != "" {
				m.beginPhoneSharingLocked(serial)
			}
		}
	}
}
