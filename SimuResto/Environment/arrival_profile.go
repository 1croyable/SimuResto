package environment

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	randomness "simuresto/SimuResto/Agents/Randomness"
)

const (
	ArrivalDir     = "arrivals"
	FormulaProfile = "default"
)

func ListArrivalProfiles() []string {
	files, err := filepath.Glob(filepath.Join(ArrivalDir, "*.csv"))
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(files))
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".csv")
		if ValidateConfigName(name) == nil && name != FormulaProfile {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}

func formulaWindow(p ArrivalPeriod, count int) randomness.ArrivalWindow {
	return randomness.ArrivalWindow{
		Count:        count,
		Start:        p.Start,
		End:          p.End,
		Peak:         p.Peak,
		SigmaLeft:    p.SigmaLeft,
		SigmaRight:   p.SigmaRight,
		UniformRatio: p.UniformRatio,
	}
}

// profileSlots returns the slots of the chosen profile for lunch and dinner. A meal without slots stays empty.
func (s Settings) profileSlots() ([2][]randomness.ArrivalSlot, error) {
	var slots [2][]randomness.ArrivalSlot
	if s.ArrivalProfile == "" || s.ArrivalProfile == FormulaProfile {
		return slots, nil
	}
	all, err := LoadArrivalProfile(s.ArrivalProfile)
	if err != nil {
		return slots, err
	}
	return s.splitSlots(all), nil
}

func (s Settings) splitSlots(all []randomness.ArrivalSlot) [2][]randomness.ArrivalSlot {
	var slots [2][]randomness.ArrivalSlot
	for _, slot := range all {
		meal := 0
		if slot.Start >= s.DinnerArrivals.Start {
			meal = 1
		}
		slots[meal] = append(slots[meal], slot)
	}
	return slots
}

// CheckArrivalSlots tells why a list of slots cannot be used with these settings.
func (s Settings) CheckArrivalSlots(slots []randomness.ArrivalSlot) error {
	if len(slots) == 0 {
		return fmt.Errorf("add at least one slot")
	}
	sorted := slices.Clone(slots)
	sortSlots(sorted)
	split := s.splitSlots(sorted)
	windows := [2]randomness.ArrivalWindow{formulaWindow(s.LunchArrivals, 0), formulaWindow(s.DinnerArrivals, 0)}
	windows[0].Slots, windows[1].Slots = split[0], split[1]
	_, err := randomness.NewArrivalProcess(windows, s.StartTime)
	return err
}

// SaveArrivalProfile writes arrivals/<name>.csv after checking the slots.
func (s Settings) SaveArrivalProfile(name string, slots []randomness.ArrivalSlot) error {
	if err := ValidateConfigName(name); err != nil {
		return err
	}
	if name == FormulaProfile {
		return fmt.Errorf("%q is a reserved name", FormulaProfile)
	}
	if err := s.CheckArrivalSlots(slots); err != nil {
		return err
	}
	sorted := slices.Clone(slots)
	sortSlots(sorted)

	var text strings.Builder
	text.WriteString("start,end,students\n")
	for _, slot := range sorted {
		fmt.Fprintf(&text, "%s,%s,%d\n", FormatClock(slot.Start), FormatClock(slot.End), int(slot.Weight))
	}
	if err := os.MkdirAll(ArrivalDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(ArrivalDir, name+".csv"), []byte(text.String()), 0o644)
}

// DeleteArrivalProfile removes arrivals/<name>.csv.
func DeleteArrivalProfile(name string) error {
	if err := ValidateConfigName(name); err != nil {
		return err
	}
	if name == FormulaProfile {
		return fmt.Errorf("%q cannot be deleted", FormulaProfile)
	}
	return os.Remove(filepath.Join(ArrivalDir, name+".csv"))
}

func sortSlots(slots []randomness.ArrivalSlot) {
	slices.SortFunc(slots, func(a, b randomness.ArrivalSlot) int { return int(a.Start - b.Start) })
}

// FormatClock writes a time of day as HH:MM.
func FormatClock(d time.Duration) string {
	return fmt.Sprintf("%02d:%02d", int(d/time.Hour), int(d%time.Hour/time.Minute))
}

// mealCounts gives the students of lunch and dinner. Slot values are students at the reference price.
func (s Settings) mealCounts(slots [2][]randomness.ArrivalSlot) [2]int {
	total := randomness.AdjustedStudentCount(s.StudentCount, s.MealPrice)
	dinner := int(math.Round(float64(total) * s.DinnerShare))
	counts := [2]int{total - dinner, dinner}

	factor := 1.0
	if s.StudentCount > 0 {
		factor = float64(total) / float64(s.StudentCount)
	}
	for meal, list := range slots {
		if len(list) == 0 {
			continue
		}
		sum := 0.0
		for _, slot := range list {
			sum += slot.Weight
		}
		counts[meal] = int(math.Round(sum * factor))
	}
	return counts
}

// EffectiveStudentCount is the number of students of the whole day, price included.
func (s Settings) EffectiveStudentCount() int {
	slots, err := s.profileSlots()
	if err != nil {
		return randomness.AdjustedStudentCount(s.StudentCount, s.MealPrice)
	}
	counts := s.mealCounts(slots)
	return counts[0] + counts[1]
}

// ArrivalWindows builds the lunch and dinner windows. A meal without slots in the profile uses the formula.
func (s Settings) ArrivalWindows() ([2]randomness.ArrivalWindow, error) {
	slots, err := s.profileSlots()
	counts := s.mealCounts(slots)
	windows := [2]randomness.ArrivalWindow{
		formulaWindow(s.LunchArrivals, counts[0]), formulaWindow(s.DinnerArrivals, counts[1]),
	}
	windows[0].Slots, windows[1].Slots = slots[0], slots[1]
	return windows, err
}

// LoadArrivalProfile reads arrivals/<name>.csv: one "start,end,students" row per slot.
func LoadArrivalProfile(name string) ([]randomness.ArrivalSlot, error) {
	if err := ValidateConfigName(name); err != nil {
		return nil, err
	}
	file, err := os.Open(filepath.Join(ArrivalDir, name+".csv"))
	if err != nil {
		return nil, fmt.Errorf("arrival profile %q not found", name)
	}
	defer file.Close()
	return parseSlots(file, name+".csv")
}

func parseSlots(reader io.Reader, label string) ([]randomness.ArrivalSlot, error) {
	var slots []randomness.ArrivalSlot
	scanner := bufio.NewScanner(reader)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(strings.TrimPrefix(scanner.Text(), "\xef\xbb\xbf"))
		if text == "" || strings.HasPrefix(text, "#") || strings.HasPrefix(strings.ToLower(text), "start") {
			continue
		}
		slot, err := parseSlot(text)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", label, line, err)
		}
		slots = append(slots, slot)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(slots) == 0 {
		return nil, fmt.Errorf("%s has no slots", label)
	}
	sortSlots(slots)
	return slots, nil
}

const maxImportSize = 64 << 10

// ImportArrivalProfile checks a CSV file given as bytes and saves it in arrivals/.
// It returns the name it was saved under, taken from the file name.
func (s Settings) ImportArrivalProfile(fileName string, data []byte) (string, error) {
	if len(data) > maxImportSize {
		return "", fmt.Errorf("%s is too large for an arrival table", fileName)
	}
	slots, err := parseSlots(bytes.NewReader(data), fileName)
	if err != nil {
		return "", err
	}
	name := freeProfileName(fileName)
	if err := s.SaveArrivalProfile(name, slots); err != nil {
		return "", fmt.Errorf("%s: %w", fileName, err)
	}
	return name, nil
}

// freeProfileName turns a file name into a valid table name that is not used yet.
func freeProfileName(fileName string) string {
	var base strings.Builder
	for _, r := range strings.TrimSuffix(fileName, filepath.Ext(fileName)) {
		if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_') {
			base.WriteRune(r)
		} else {
			base.WriteRune('_')
		}
	}
	name := base.String()
	if len(name) > MaxConfigName-4 {
		name = name[:MaxConfigName-4]
	}
	if name == "" || name == FormulaProfile {
		name = "imported"
	}
	taken := ListArrivalProfiles()
	candidate := name
	for i := 2; slices.Contains(taken, candidate); i++ {
		candidate = fmt.Sprintf("%s_%d", name, i)
	}
	return candidate
}

func parseSlot(text string) (randomness.ArrivalSlot, error) {
	parts := strings.Split(strings.ReplaceAll(text, ";", ","), ",")
	if len(parts) != 3 {
		return randomness.ArrivalSlot{}, fmt.Errorf("expected start,end,students")
	}
	return ParseArrivalSlot(parts[0], parts[1], parts[2])
}

// ParseArrivalSlot reads one slot from its three texts: HH:MM, HH:MM and a number of students.
func ParseArrivalSlot(startText, endText, studentsText string) (randomness.ArrivalSlot, error) {
	unquote := func(text string) string { return strings.Trim(strings.TrimSpace(text), `"`) }
	startText, endText, studentsText = unquote(startText), unquote(endText), unquote(studentsText)
	start, err := parseClock(strings.TrimSpace(startText))
	if err != nil {
		return randomness.ArrivalSlot{}, err
	}
	end, err := parseClock(strings.TrimSpace(endText))
	if err != nil {
		return randomness.ArrivalSlot{}, err
	}
	students, err := strconv.Atoi(strings.TrimSpace(studentsText))
	if err != nil || students < 0 {
		return randomness.ArrivalSlot{}, fmt.Errorf("students must be a whole number, 0 or more")
	}
	return randomness.ArrivalSlot{Start: start, End: end, Weight: float64(students)}, nil
}

func parseClock(text string) (time.Duration, error) {
	var hours, minutes int
	if n, err := fmt.Sscanf(text, "%d:%d", &hours, &minutes); n != 2 || err != nil ||
		hours < 0 || hours > 24 || minutes < 0 || minutes > 59 {
		return 0, fmt.Errorf("time %q must look like HH:MM", text)
	}
	return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute, nil
}
