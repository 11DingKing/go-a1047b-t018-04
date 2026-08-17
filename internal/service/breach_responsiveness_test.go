package service

import (
	"testing"
	"time"

	"arcticcargoserver/internal/domain"
)

// callBudget is how long a single monitoring/customs call may take before the
// voyage console is considered stuck.
const callBudget = 5 * time.Second

// mustFinish fails the test if fn has not returned within callBudget.
func mustFinish(t *testing.T, what string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(callBudget):
		t.Fatalf("%s did not return within %s", what, callBudget)
	}
}

func monitoredCargo(t *testing.T, svc *Service) {
	t.Helper()
	seedBatteryCargo(t, svc, "c1", "owner1")
	if _, err := svc.RegisterSlot(domain.Slot{ID: "s1", Section: "A", NearCooler: true}); err != nil {
		t.Fatalf("slot s1: %v", err)
	}
	if _, err := svc.SetThreshold("mon1", "sn1", "s1", "c1", domain.TemperatureRange{Min: 5, Max: 15}); err != nil {
		t.Fatalf("threshold: %v", err)
	}
	if _, err := svc.AssignSlot("disp1", "s1", "c1", 0); err != nil {
		t.Fatalf("assign s1: %v", err)
	}
}

func TestInRangeReadingReturnsPromptly(t *testing.T) {
	svc, clk, _ := newTestService(t)
	monitoredCargo(t, svc)

	var created bool
	var err error
	mustFinish(t, "in-range reading submission", func() {
		_, created, err = svc.SubmitReading("mon1", "sn1", 10, clk.Now())
	})
	if err != nil || created {
		t.Fatalf("in-range reading: created=%v err=%v, want created=false err=nil", created, err)
	}
}

func TestOutOfRangeReadingReturnsPromptlyWithAnAlarm(t *testing.T) {
	svc, clk, _ := newTestService(t)
	monitoredCargo(t, svc)

	var alarm domain.Alarm
	var created bool
	var err error
	mustFinish(t, "out-of-range reading submission", func() {
		alarm, created, err = svc.SubmitReading("mon1", "sn1", 20, clk.Now())
	})
	if err != nil {
		t.Fatalf("out-of-range reading: %v", err)
	}
	if !created {
		t.Fatal("out-of-range reading must open an alarm")
	}
	if alarm.Level != domain.AlarmLevel3 {
		t.Fatalf("battery deviation alarm level = %d, want 3", alarm.Level)
	}
}

func TestCustomsClearanceReturnsPromptly(t *testing.T) {
	svc, clk, _ := newTestService(t)
	monitoredCargo(t, svc)
	if _, _, err := svc.SubmitReading("mon1", "sn1", 10, clk.Now()); err != nil {
		t.Fatalf("reading: %v", err)
	}

	var err error
	mustFinish(t, "customs clearance", func() {
		_, err = svc.ClearCustoms("c1", "customs1")
	})
	if err != nil {
		t.Fatalf("customs clearance: %v", err)
	}
}

func TestConsoleStaysUsableAfterADeviation(t *testing.T) {
	svc, clk, _ := newTestService(t)
	monitoredCargo(t, svc)

	started := make(chan struct{})
	go func() {
		close(started)
		_, _, _ = svc.SubmitReading("mon1", "sn1", 20, clk.Now())
	}()
	<-started
	time.Sleep(500 * time.Millisecond)

	mustFinish(t, "cargo lookup after a deviation", func() { svc.Cargo("c1") })
	mustFinish(t, "loading plan lookup after a deviation", func() { svc.Plan() })
	mustFinish(t, "alarm listing after a deviation", func() { svc.Alarms() })
	mustFinish(t, "temperature record after a deviation", func() { svc.TemperatureRecord("c1") })
	mustFinish(t, "cargo listing after a deviation", func() { svc.CargoList() })
}

func TestAlarmAckAndResolveAfterADeviationReturnPromptly(t *testing.T) {
	svc, clk, _ := newTestService(t)
	monitoredCargo(t, svc)

	var alarm domain.Alarm
	mustFinish(t, "out-of-range reading submission", func() {
		alarm, _, _ = svc.SubmitReading("mon1", "sn1", 20, clk.Now())
	})
	if alarm.ID == "" {
		t.Fatal("no alarm was opened for the deviation")
	}
	mustFinish(t, "alarm acknowledgement", func() {
		if err := svc.AckAlarm(alarm.ID, "monitor1"); err != nil {
			t.Errorf("ack: %v", err)
		}
	})
	mustFinish(t, "alarm resolution", func() {
		if err := svc.ResolveAlarm(alarm.ID); err != nil {
			t.Errorf("resolve: %v", err)
		}
	})
}
