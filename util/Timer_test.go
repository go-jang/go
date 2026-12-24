package util_test

import (
	"fmt"
	"math/rand"
	"testing"
	"time"

	"github.com/go-jang/go/util"
	"github.com/stretchr/testify/require"
)

func Test_Timer_ScheduleWithDelayPeriod(t *testing.T) {
	t.Run("subsribtion test'", func(t *testing.T) {
		t.Skip("for manual run")
		timer := util.NewTimer()
		timer.ScheduleWithDelayPeriod(util.NewTimerTask(func() {
			fmt.Println(time.Now())
			time.Sleep(time.Duration(rand.Intn(2000)) * time.Millisecond)
		}), time.Second, time.Second)
		time.Sleep(15 * time.Second)
	})
}

func Test_Timer_ScheduleWithDelayPeriodFixedRate(t *testing.T) {
	t.Run("subsribtion test'", func(t *testing.T) {
		t.Skip("for manual run")
		timer := util.NewTimer()
		timer.ScheduleWithDelayPeriodFixedRate(util.NewTimerTask(func() {
			fmt.Println(time.Now())
			time.Sleep(time.Duration(rand.Intn(2000)) * time.Millisecond)
		}), time.Second, time.Second)
		time.Sleep(15 * time.Second)
	})
}

func Test_Timer_ScheduleAtFixedRateAtTimeWithPeriod(t *testing.T) {
	t.Run("subsribtion test'", func(t *testing.T) {
		t.Skip("for manual run")
		moment := time.Now().Add(10 * time.Second)
		timer := util.NewTimer()
		timer.ScheduleAtTime(util.NewTimerTask(func() {
			fmt.Println(time.Now())
		}), moment)
		time.Sleep(15 * time.Second)
	})
}

func TestTimerScheduleWithDelay(t *testing.T) {
	timer := util.NewTimer()
	defer timer.Cancel()

	executed := make(chan struct{}, 1)

	timer.ScheduleWithDelay(util.NewTimerTask(func() {
		executed <- struct{}{}
	}), 10*time.Millisecond)

	select {
	case <-executed:
	case <-time.After(5 * time.Second):
		t.Fatal("Scheduled task was not executed")
	}
}

func TestTimerDuplicateScheduling(t *testing.T) {
	timer := util.NewTimer()
	defer timer.Cancel()

	task := util.NewTimerTask(func() {})
	timer.ScheduleWithDelay(task, time.Hour)

	require.Panics(t, func() {
		timer.ScheduleWithDelay(task, time.Hour)
	})
}

func TestTimerDuplicateSchedulingAcrossTimers(t *testing.T) {
	timer1 := util.NewTimer()
	defer timer1.Cancel()

	timer2 := util.NewTimer()
	defer timer2.Cancel()

	task := util.NewTimerTask(func() {})
	timer1.ScheduleWithDelay(task, time.Hour)

	require.Panics(t, func() {
		timer2.ScheduleWithDelay(task, time.Hour)
	})
}

func TestTimerScheduleCancelledTask(t *testing.T) {
	timer := util.NewTimer()
	defer timer.Cancel()

	task := util.NewTimerTask(func() {})
	task.Cancel()

	require.Panics(t, func() {
		timer.ScheduleWithDelay(task, time.Hour)
	})
}

func TestTimerScheduleAfterCancel(t *testing.T) {
	timer := util.NewTimer()
	timer.Cancel()

	require.Panics(t, func() {
		timer.ScheduleWithDelay(util.NewTimerTask(func() {}), time.Hour)
	})
}

func TestTimerRepeatedCancel(t *testing.T) {
	timer := util.NewTimer()

	require.NotPanics(t, func() {
		timer.Cancel()
		timer.Cancel()
	})
}
