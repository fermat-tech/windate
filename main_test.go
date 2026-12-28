package main

import (
	"testing"
	"time"
)

// setLocal points time.Local at a zone for one test, as TZ does at startup.
func setLocal(t *testing.T, zone string) {
	t.Helper()
	loc, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })
}

func checkParse(t *testing.T, in string, want time.Time) {
	t.Helper()
	got, err := parseDate(in)
	if err != nil {
		t.Errorf("parseDate(%q): %v", in, err)
	} else if !got.Equal(want) {
		t.Errorf("parseDate(%q) = %v, want %v", in, got.UTC(), want.UTC())
	}
}

// Every date form must accept every spelling of a zone.
func TestParseZones(t *testing.T) {
	setLocal(t, "America/Los_Angeles")
	want := time.Date(2026, 12, 12, 3, 24, 0, 0, time.UTC)
	for _, zone := range []string{"CST", "cst", "-0600", "-06:00", "-06"} {
		for _, in := range []string{
			"Fri Dec 11 21:24:00 " + zone + " 2026",
			"Dec 11 21:24:00 " + zone + " 2026",
			"Dec 11 9:24 PM " + zone + " 2026",
			"Fri Dec 11 2026 21:24:00 " + zone,
			"Friday, December 11, 2026 9:24pm " + zone,
			"Fri, 11 Dec 2026 21:24:00 " + zone,
			"Fri 11 Dec 2026 09:24:00 PM " + zone,
			"11 Dec 26 21:24 " + zone,
			"11-Dec-2026 21:24 " + zone,
			"2026-12-11 21:24:00 " + zone,
			"2026-12-11 21:24 " + zone,
			"12/11/2026 21:24 " + zone,
		} {
			checkParse(t, in, want)
		}
	}
	checkParse(t, "2026-12-11 21:24:00-06:00", want)
	checkParse(t, "2026-12-11T21:24:00-06:00", want)
	checkParse(t, "2026-12-11T21:24:00,000000000-06:00", want)
	checkParse(t, "2026-12-12T03:24:00Z", want)
	checkParse(t, "2026-12-11T21-06:00", want.Add(-24*time.Minute))
}

// Whatever date prints by default must parse back to the same instant, in the
// zone it was printed in.
func TestDefaultOutputRoundTrips(t *testing.T) {
	for _, zone := range []string{
		"America/Chicago", "America/Los_Angeles", "America/St_Johns", "Europe/London",
		"Europe/Dublin", "Europe/Moscow", "Asia/Kolkata", "Asia/Shanghai", "Asia/Dubai",
		"Asia/Kathmandu", "Asia/Tokyo", "Australia/Adelaide", "Pacific/Auckland", "UTC",
	} {
		t.Run(zone, func(t *testing.T) {
			setLocal(t, zone)
			year := time.Now().Year()
			for _, month := range []time.Month{time.January, time.July} {
				for _, day := range []int{1, 11} {
					want := time.Date(year, month, day, 21, 24, 5, 0, time.Local)
					checkParse(t, want.Format("Mon Jan _2 15:04:05 MST 2006"), want)
				}
			}
		})
	}
}

// Every abbreviation in the table must work in the default output's position.
func TestZoneTable(t *testing.T) {
	setLocal(t, "UTC")
	for abbrev, off := range zoneAbbrevOffset {
		want, err := time.Parse("2006-01-02 15:04:05 -0700", "2026-12-11 21:24:00 "+off)
		if err != nil {
			t.Fatal(err)
		}
		checkParse(t, "Fri Dec 11 21:24:00 "+abbrev+" 2026", want)
	}
}

func TestTimeOnlyWithZone(t *testing.T) {
	setLocal(t, "America/Los_Angeles")
	y, m, d := time.Now().Date()
	checkParse(t, "21:24 CST", time.Date(y, m, d, 21, 24, 0, 0, time.FixedZone("", -6*3600)))
}

func TestRejectsBadZones(t *testing.T) {
	setLocal(t, "America/Chicago")
	for _, in := range []string{
		"Fri Dec 11 21:24:00 XYZ 2026",
		"2026-12-11 21:24:00 +9900",
		"2026-12-11 21:24:00 +0575",
	} {
		if got, err := parseDate(in); err == nil {
			t.Errorf("parseDate(%q) = %v, want an error", in, got)
		}
	}
}
