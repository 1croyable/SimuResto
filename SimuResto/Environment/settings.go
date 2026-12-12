package environment

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	randomness "simuresto/SimuResto/Agents/Randomness"
)

const (
	SaucePickupTime = 6 * time.Second
	WaterPickupTime = 5 * time.Second
)

type Settings struct {
	StartTime time.Duration `group:"Time"`
	EndTime   time.Duration `group:"Time"` // the simulation stops at this time of day

	// Students
	StudentCount int           `group:"Students"`
	MealPrice    float64       `group:"Students"` // 1 or 3.3 EUR
	BasePatience time.Duration `group:"Students"`

	ArrivalProfile string `group:"Students"` // "default" or a file name in arrivals/

	// Movement and queues
	QueueSpacing float64 `group:"Movement"`
	WalkingSpeed float64 `group:"Movement"` // Map units / simulated second

	// Simulation timing and rendering
	FramesPerSecond int `group:"Display"`
	TicksPerSecond  int `group:"Display"`

	// Staff and service
	ServiceTime     time.Duration `group:"Time"`
	RestockDuration time.Duration `group:"Time"`

	PaymentTime time.Duration `group:"Time"`

	ChoiceTemperature float64 `group:"Students"` // food selection

	// Dining and sauce station
	MinDiningTime time.Duration `group:"Time"`
	MaxDiningTime time.Duration `group:"Time"`
	SaucePortions int           `group:"Counters"` // initial and maximum sauce stock

	StationCapacity       int           `group:"Counters"` // longest queue at each water or sauce station
	SauceRestockThreshold int           `group:"Counters"` // the cook refills the sauce at or below this stock
	SauceRefillTime       time.Duration `group:"Time"`

	Lunch  MealPeriod `group:"Lunch"`
	Dinner MealPeriod `group:"Dinner"`

	LunchArrivals  ArrivalPeriod `group:"Lunch"`
	DinnerArrivals ArrivalPeriod `group:"Dinner"`
	DinnerShare    float64       `group:"Dinner"`
}

type MealPeriod struct {
	Open          time.Duration
	Close         time.Duration
	Fruit         bool
	SecondCashier bool
}

type ArrivalPeriod struct {
	Start, End            time.Duration
	Peak                  time.Duration
	SigmaLeft, SigmaRight time.Duration
	UniformRatio          float64
}

func DefaultSettings() Settings {
	return Settings{
		StartTime: 11*time.Hour + 10*time.Minute,
		EndTime:   20*time.Hour + 30*time.Minute,

		StudentCount: 1000,
		MealPrice:    randomness.ReferenceMealPrice,
		BasePatience: 10 * time.Minute,

		ArrivalProfile: FormulaProfile,

		QueueSpacing: 16,
		WalkingSpeed: 180,

		FramesPerSecond: 60,
		TicksPerSecond:  60,

		ServiceTime:     2 * time.Second,
		RestockDuration: 10 * time.Second,

		PaymentTime: 4 * time.Second,

		ChoiceTemperature: 0.3,
		MinDiningTime:     8 * time.Minute,
		MaxDiningTime:     20 * time.Minute,
		SaucePortions:     100,
		StationCapacity:   8,

		SauceRestockThreshold: 20,
		SauceRefillTime:       30 * time.Second,

		Lunch: MealPeriod{
			Open: 11*time.Hour + 30*time.Minute, Close: 13*time.Hour + 45*time.Minute,
			Fruit: true, SecondCashier: true,
		},
		Dinner: MealPeriod{Open: 18*time.Hour + 15*time.Minute, Close: 20*time.Hour + 30*time.Minute},

		LunchArrivals: ArrivalPeriod{
			Start:        11*time.Hour + 10*time.Minute, // 11:10
			End:          13*time.Hour + 35*time.Minute, // 13:35
			Peak:         11*time.Hour + 25*time.Minute, // 11:25
			SigmaLeft:    20 * time.Minute,
			SigmaRight:   35 * time.Minute,
			UniformRatio: 0.20,
		},

		DinnerArrivals: ArrivalPeriod{
			Start:        18*time.Hour + 5*time.Minute,  // 18:05
			End:          20*time.Hour + 20*time.Minute, // 20:20
			Peak:         18*time.Hour + 30*time.Minute, // 18:30
			SigmaLeft:    20 * time.Minute,
			SigmaRight:   30 * time.Minute,
			UniformRatio: 0.20,
		},

		DinnerShare: 0.35,
	}
}

// used for UI
type SettingField struct {
	Key    string
	Group  string
	Label  string
	Value  string
	Hint   string
	IsBool bool
}

var durationType = reflect.TypeOf(time.Duration(0))

func (s Settings) Fields() []SettingField {
	return collectFields(make([]SettingField, 0, 40), reflect.ValueOf(s), "", "")
}

// collectFields adds every editable field
func collectFields(fields []SettingField, value reflect.Value, prefix, group string) []SettingField {
	typ := value.Type()
	for i := 0; i < value.NumField(); i++ {
		spec := typ.Field(i)

		if !spec.IsExported() {
			continue
		}

		value := value.Field(i)
		key := spec.Name
		if tag, tagged := spec.Tag.Lookup("group"); tagged {
			group = tag
		}

		if prefix != "" {
			key = prefix + "." + key
		}

		if value.Kind() == reflect.Struct {
			fields = collectFields(fields, value, key, group)
			continue
		}
		entry := SettingField{Key: key, Group: group, Label: prettySettingName(key)}

		switch {
		case value.Type() == durationType:
			if clockSetting(key) {
				d := time.Duration(value.Int())
				entry.Value = fmt.Sprintf("%02d:%02d", int(d/time.Hour), int((d%time.Hour)/time.Minute))
				entry.Hint = "HH:MM"
			} else {
				entry.Value = time.Duration(value.Int()).String()
				entry.Hint = "duration: 10m / 2s"
			}
		case value.Kind() == reflect.Int, value.Kind() == reflect.Int64:
			entry.Value = strconv.FormatInt(value.Int(), 10)
			entry.Hint = "integer"
		case value.Kind() == reflect.Float64:
			entry.Value = strconv.FormatFloat(value.Float(), 'f', -1, 64)
			entry.Hint = "decimal"
			if key == "MealPrice" {
				entry.Hint = "1 or 3.3 EUR"
			}
		case value.Kind() == reflect.String:
			entry.Value = value.String()
			entry.Hint = "click or Space to choose a profile"
		case value.Kind() == reflect.Bool:
			entry.IsBool = true
			entry.Value = "No"

			if value.Bool() {
				entry.Value = "Yes"
			}

			entry.Hint = "click or Space to toggle (Yes / No)"
		default:
			continue
		}

		fields = append(fields, entry)
	}
	return fields
}

func (s *Settings) SetField(key, input string) error {
	value := reflect.ValueOf(s).Elem()
	for _, component := range strings.Split(key, ".") {
		if value.Kind() != reflect.Struct {
			return fmt.Errorf("unknown setting %q", key)
		}
		value = value.FieldByName(component)
		if !value.IsValid() || !value.CanSet() {
			return fmt.Errorf("unknown setting %q", key)
		}
	}

	input = strings.TrimSpace(input)
	var err error
	switch {
	case value.Type() == durationType:
		var duration time.Duration
		if clockSetting(key) {
			duration, err = parseSettingClock(input)
		} else {
			duration, err = time.ParseDuration(input)
		}
		if err == nil {
			value.SetInt(int64(duration))
		}
	case value.Kind() == reflect.Int, value.Kind() == reflect.Int64:
		var n int64
		n, err = strconv.ParseInt(input, 10, 64)
		if err == nil && value.OverflowInt(n) {
			err = fmt.Errorf("integer out of range")
		}
		if err == nil {
			value.SetInt(n)
		}
	case value.Kind() == reflect.Float64:
		var f float64
		f, err = strconv.ParseFloat(input, 64)
		if err == nil && (math.IsNaN(f) || math.IsInf(f, 0)) {
			err = fmt.Errorf("finite number required")
		}
		if err == nil {
			value.SetFloat(f)
		}
	case value.Kind() == reflect.String:
		if input == "" || input == "formula" {
			input = FormulaProfile
		}
		if input != FormulaProfile {
			err = ValidateConfigName(input)
		}
		if err == nil {
			value.SetString(input)
		}
	case value.Kind() == reflect.Bool:
		var enabled bool
		switch strings.ToLower(input) {
		case "yes":
			enabled = true
		case "no":
			enabled = false
		default:
			enabled, err = strconv.ParseBool(input)
		}
		if err == nil {
			value.SetBool(enabled)
		}
	default:
		err = fmt.Errorf("unsupported setting type")
	}
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return nil
}

func clockSetting(key string) bool {
	switch key {
	case "StartTime", "EndTime",
		"Lunch.Open", "Lunch.Close", "Dinner.Open", "Dinner.Close",
		"LunchArrivals.Start", "LunchArrivals.End", "LunchArrivals.Peak",
		"DinnerArrivals.Start", "DinnerArrivals.End", "DinnerArrivals.Peak":
		return true
	}
	return false
}

func parseSettingClock(input string) (time.Duration, error) {
	parts := strings.Split(input, ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("use HH:MM")
	}
	hour, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, fmt.Errorf("invalid hour")
	}
	minute, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, fmt.Errorf("invalid minute")
	}
	if hour < 0 || hour >= 24 || minute < 0 || minute >= 60 {
		return 0, fmt.Errorf("time must be between 00:00 and 23:59")
	}
	return time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute, nil
}

func prettySettingName(key string) string {
	parts := strings.Split(key, ".")
	for i, part := range parts {
		var b strings.Builder
		var previous rune
		for j, r := range part {
			if j > 0 && unicode.IsUpper(r) && (unicode.IsLower(previous) || unicode.IsDigit(previous)) {
				b.WriteRune(' ')
			}
			b.WriteRune(r)
			previous = r
		}
		parts[i] = b.String()
	}
	return strings.Join(parts, " / ")
}

// checks simulation invariants before creating Environment.
func (s Settings) Validate() error {
	positive := func(name string, v time.Duration) error {
		if v <= 0 {
			return fmt.Errorf("%s must be positive", name)
		}
		return nil
	}
	positiveFloat := func(name string, v float64) error {
		if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("%s must be a positive finite number", name)
		}
		return nil
	}
	if s.StartTime < 0 || s.StartTime >= 24*time.Hour {
		return fmt.Errorf("Start Time must be between 00:00 and 23:59")
	}
	if s.EndTime <= s.StartTime || s.EndTime > 24*time.Hour {
		return fmt.Errorf("End Time must be after Start Time and at most 24:00")
	}
	if s.StudentCount <= 0 {
		return fmt.Errorf("Student Count must be positive")
	}
	if math.Abs(s.MealPrice-randomness.ReducedMealPrice) > 1e-9 &&
		math.Abs(s.MealPrice-randomness.ReferenceMealPrice) > 1e-9 {
		return fmt.Errorf("Meal Price must be 1 or 3.3")
	}
	if err := positive("Base Patience", s.BasePatience); err != nil {
		return err
	}
	if err := positiveFloat("Queue Spacing", s.QueueSpacing); err != nil {
		return err
	}
	if err := positiveFloat("Walking Speed", s.WalkingSpeed); err != nil {
		return err
	}
	if s.FramesPerSecond <= 0 || s.TicksPerSecond <= 0 {
		return fmt.Errorf("FPS and TPS must be positive")
	}
	for _, item := range []struct {
		name     string
		duration time.Duration
	}{
		{"Service Time", s.ServiceTime}, {"Restock Duration", s.RestockDuration},
		{"Payment Time", s.PaymentTime}, {"Min Dining Time", s.MinDiningTime},
		{"Sauce Refill Time", s.SauceRefillTime},
	} {
		if err := positive(item.name, item.duration); err != nil {
			return err
		}
	}
	if s.MaxDiningTime < s.MinDiningTime {
		return fmt.Errorf("Max Dining Time must be at least Min Dining Time")
	}
	if s.SaucePortions < 0 {
		return fmt.Errorf("Sauce Portions must be non-negative")
	}
	if s.SauceRestockThreshold < 0 {
		return fmt.Errorf("Sauce Restock Threshold must be non-negative")
	}
	if s.SaucePortions > 0 && s.SauceRestockThreshold >= s.SaucePortions {
		return fmt.Errorf("Sauce Restock Threshold must be below Sauce Portions")
	}
	if s.StationCapacity <= 0 {
		return fmt.Errorf("Station Capacity must be positive")
	}
	if s.ChoiceTemperature < 0 || math.IsNaN(s.ChoiceTemperature) || math.IsInf(s.ChoiceTemperature, 0) {
		return fmt.Errorf("Choice Temperature must be a non-negative finite number")
	}
	if s.DinnerShare < 0 || s.DinnerShare > 1 || math.IsNaN(s.DinnerShare) {
		return fmt.Errorf("Dinner Share must be between 0 and 1")
	}
	if err := s.Lunch.validate("Lunch"); err != nil {
		return err
	}
	if err := s.Dinner.validate("Dinner"); err != nil {
		return err
	}
	if s.Lunch.Close > s.Dinner.Open {
		return fmt.Errorf("Lunch must close before Dinner opens")
	}
	if err := s.LunchArrivals.validate("Lunch Arrivals"); err != nil {
		return err
	}
	if err := s.DinnerArrivals.validate("Dinner Arrivals"); err != nil {
		return err
	}
	if s.LunchArrivals.End > s.DinnerArrivals.Start {
		return fmt.Errorf("Lunch and Dinner arrival windows must not overlap")
	}
	windows, err := s.ArrivalWindows()
	if err == nil {
		_, err = randomness.NewArrivalProcess(windows, s.StartTime)
	}
	if err != nil {
		return fmt.Errorf("Arrival Profile: %w", err)
	}
	return nil
}

func (h MealPeriod) validate(name string) error {
	if h.Open < 0 || h.Close > 24*time.Hour || h.Open >= h.Close {
		return fmt.Errorf("%s: Open must be before Close", name)
	}
	return nil
}

func (p ArrivalPeriod) validate(name string) error {
	// in one day; arrival: Start <= Peak <= End; legal sigma and uniform distribution ratio
	if p.Start < 0 || p.End > 24*time.Hour ||
		p.Peak <= p.Start || p.Peak >= p.End ||
		p.SigmaLeft <= 0 || p.SigmaRight <= 0 ||
		math.IsNaN(p.UniformRatio) || p.UniformRatio < 0 || p.UniformRatio > 1 {
		return fmt.Errorf("%s: invalid parameters", name)
	}
	return nil
}
