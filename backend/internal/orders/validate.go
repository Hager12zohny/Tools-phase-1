package orders

import (
	"strings"
	"time"
	_ "time/tzdata"

	"bostalite/internal/platform"
)

const (
	maxWeightKg      = 100
	maxDeliveryFee   = 10000
	maxDaysInAdvance = 30
)

var cairo = func() *time.Location {
	loc, err := time.LoadLocation("Africa/Cairo")
	if err != nil {
		return time.FixedZone("EET", 2*60*60)
	}
	return loc
}()

var slotEndHour = map[string]int{"morning": 12, "afternoon": 17, "evening": 21}

type createInput struct {
	PickupAddress      string   `json:"pickup_address"`
	DropoffAddress     string   `json:"dropoff_address"`
	RecipientName      string   `json:"recipient_name"`
	RecipientPhone     string   `json:"recipient_phone"`
	PackageDescription string   `json:"package_description"`
	PackageWeightKg    *float64 `json:"package_weight_kg"`
	DeliveryFee        *float64 `json:"delivery_fee"`
	DeliveryDate       string   `json:"delivery_date"`
	DeliveryTimeSlot   string   `json:"delivery_time_slot"`
}

func (in *createInput) normalize() {
	in.PickupAddress = platform.CollapseSpaces(in.PickupAddress)
	in.DropoffAddress = platform.CollapseSpaces(in.DropoffAddress)
	in.RecipientName = platform.CollapseSpaces(in.RecipientName)
	in.RecipientPhone = platform.NormalizeEgyptPhone(in.RecipientPhone)
	in.PackageDescription = strings.TrimSpace(in.PackageDescription)
	in.DeliveryDate = strings.TrimSpace(in.DeliveryDate)
	in.DeliveryTimeSlot = strings.TrimSpace(in.DeliveryTimeSlot)
}

func addError(errs map[string]string, field, msg string) {
	if msg != "" {
		errs[field] = msg
	}
}

func weightError(w *float64) string {
	switch {
	case w == nil:
		return "Weight is required"
	case *w <= 0:
		return "Weight must be greater than 0"
	case *w > maxWeightKg:
		return "Weight cannot exceed 100 kg"
	case !platform.HasMaxDecimals(*w, 2):
		return "Weight can have at most 2 decimal places"
	}
	return ""
}

func feeError(f *float64) string {
	switch {
	case f == nil:
		return "Delivery fee is required"
	case *f < 0:
		return "Delivery fee cannot be negative"
	case *f > maxDeliveryFee:
		return "Delivery fee cannot exceed 10,000 EGP"
	case !platform.HasMaxDecimals(*f, 2):
		return "Delivery fee can have at most 2 decimal places"
	}
	return ""
}

func (in createInput) validate(now time.Time) map[string]string {
	errs := map[string]string{}
	addError(errs, "pickup_address", platform.TextError("Pickup location", in.PickupAddress, 10, 300))
	addError(errs, "dropoff_address", platform.TextError("Drop-off location", in.DropoffAddress, 10, 300))
	if errs["dropoff_address"] == "" && strings.EqualFold(in.PickupAddress, in.DropoffAddress) {
		errs["dropoff_address"] = "Drop-off location must differ from pickup location"
	}
	addError(errs, "recipient_name", platform.PersonNameError("Recipient name", in.RecipientName))
	addError(errs, "recipient_phone", platform.EgyptPhoneError("Recipient phone", in.RecipientPhone))
	addError(errs, "package_description", platform.TextError("Package details", in.PackageDescription, 3, 500))
	addError(errs, "package_weight_kg", weightError(in.PackageWeightKg))
	addError(errs, "delivery_fee", feeError(in.DeliveryFee))

	endHour, slotOK := slotEndHour[in.DeliveryTimeSlot]
	if !slotOK {
		errs["delivery_time_slot"] = "Choose morning, afternoon or evening"
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, cairo)
	date, err := time.ParseInLocation(time.DateOnly, in.DeliveryDate, cairo)
	switch {
	case in.DeliveryDate == "":
		errs["delivery_date"] = "Delivery date is required"
	case err != nil:
		errs["delivery_date"] = "Delivery date must be a valid date (YYYY-MM-DD)"
	case date.Before(today):
		errs["delivery_date"] = "Delivery date cannot be in the past"
	case date.After(today.AddDate(0, 0, maxDaysInAdvance)):
		errs["delivery_date"] = "Delivery date must be within the next 30 days"
	case slotOK && date.Equal(today) && now.Hour() >= endHour-1:
		errs["delivery_time_slot"] = "This time slot is too soon for today; choose a later slot or another day"
	}
	return errs
}

type statusInput struct {
	Status string `json:"status"`
}
