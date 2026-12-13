package testharness_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/groomygaadi/api/internal/testharness"
)

func TestLaunchCouponEmailBookingAndReviews(t *testing.T) {
	t.Parallel()
	env := testharness.NewEnv(t)
	anon := env.AnonClient()

	day := testharness.BookableDay(0)
	slotStart := testharness.BookableStart(day, 10, 0)
	slotEnd := slotStart.Add(testharness.SlotDuration)
	slotBody := map[string]any{
		"zone_id":    testharness.ZoneSouthBLR,
		"slot_start": slotStart.Format(time.RFC3339),
		"slot_end":   slotEnd.Format(time.RFC3339),
	}

	anon.Post(t, "/v1/public/launch-bookings", map[string]any{
		"full_name": "Asha Rao", "email": "asha@example.in", "phone_e164": "+919811122233",
		"pincode": "560102", "service_id": testharness.ServiceBasic,
		"consent_granted": false, "consent_text_version": "v1",
		"zone_id": slotBody["zone_id"], "slot_start": slotBody["slot_start"], "slot_end": slotBody["slot_end"],
	}).MustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")

	anon.Post(t, "/v1/public/launch-bookings", map[string]any{
		"full_name": "Asha Rao", "email": "asha@example.in", "phone_e164": "+919811122233",
		"pincode": "560102", "service_id": testharness.ServiceBasic,
		"consent_granted": true, "consent_text_version": "v1",
	}).MustProblem(t, http.StatusBadRequest, "VALIDATION_FAILED")

	first := anon.Post(t, "/v1/public/launch-bookings", map[string]any{
		"full_name": "Asha Rao", "email": "asha@example.in", "phone_e164": "+919811122233",
		"pincode": "560102", "service_id": testharness.ServiceBasic,
		"consent_granted": true, "consent_text_version": "v1",
		"zone_id": slotBody["zone_id"], "slot_start": slotBody["slot_start"], "slot_end": slotBody["slot_end"],
	}).MustStatus(t, http.StatusCreated).JSON(t)
	code, _ := first["coupon_code"].(string)
	if !strings.HasPrefix(code, "GG200-") || first["email_sent"] != true {
		t.Fatalf("expected coupon and email delivery, got %+v", first)
	}
	if first["slot_start"] == nil || first["slot_end"] == nil {
		t.Fatalf("expected booked slot on the launch request, got %+v", first)
	}
	if n := env.Count(t, `SELECT count(*) FROM sandbox_outbox WHERE capability = 'EMAIL' AND recipient = $1`, "asha@example.in"); n < 1 {
		t.Fatalf("expected customer confirmation email, got %d", n)
	}
	if n := env.Count(t, `SELECT count(*) FROM sandbox_outbox WHERE capability = 'EMAIL' AND recipient = $1`, "hs125689@gmail.com"); n < 1 {
		t.Fatalf("expected form inbox email, got %d", n)
	}
	if n := env.Count(t, `SELECT count(*) FROM outbound_emails WHERE to_email = $1 AND template_key = 'LAUNCH_CONFIRMATION' AND status = 'SENT'`, "asha@example.in"); n < 1 {
		t.Fatalf("expected outbound customer confirmation, got %d", n)
	}
	if n := env.Count(t, `SELECT count(*) FROM outbound_emails WHERE to_email = $1 AND template_key = 'LAUNCH_FORM' AND status = 'SENT'`, "hs125689@gmail.com"); n < 1 {
		t.Fatalf("expected outbound form inbox email, got %d", n)
	}

	open := anon.Get(t, "/v1/public/slots?zone_id="+testharness.ZoneSouthBLR+"&from_date="+day.Format("2006-01-02")+"&to_date="+day.Format("2006-01-02")).
		MustStatus(t, http.StatusOK).JSON(t)
	days, _ := open["days"].([]any)
	if len(days) != 1 {
		t.Fatalf("expected one slot day, got %+v", open)
	}
	for _, raw := range days[0].(map[string]any)["slots"].([]any) {
		slot := raw.(map[string]any)
		if slot["slot_start"] == slotStart.Format(time.RFC3339) || slot["slot_start"] == slotStart.UTC().Format(time.RFC3339) {
			t.Fatalf("booked launch slot is still listed: %+v", slot)
		}
	}

	anon.Post(t, "/v1/public/launch-bookings", map[string]any{
		"full_name": "Ravi Shah", "email": "ravi@example.in", "phone_e164": "+919811122244",
		"pincode": "560102", "service_id": testharness.ServiceBasic,
		"consent_granted": true, "consent_text_version": "v1",
		"zone_id": slotBody["zone_id"], "slot_start": slotBody["slot_start"], "slot_end": slotBody["slot_end"],
	}).MustProblem(t, http.StatusConflict, "VERSION_CONFLICT")

	second := anon.Post(t, "/v1/public/launch-bookings", map[string]any{
		"full_name": "Asha Rao", "email": "asha@example.in", "phone_e164": "+919811122233",
		"pincode": "560102", "consent_granted": true, "consent_text_version": "v1",
		"zone_id": slotBody["zone_id"], "slot_start": slotBody["slot_start"], "slot_end": slotBody["slot_end"],
	}).MustStatus(t, http.StatusCreated).JSON(t)
	if second["coupon_code"] != code {
		t.Fatalf("repeat submit minted a new coupon: %v vs %v", second["coupon_code"], code)
	}
	if n := env.Count(t, `SELECT count(*) FROM coupons`); n != 1 {
		t.Fatalf("expected 1 coupon, got %d", n)
	}

	customer := env.NewCustomer(t, "+919811122233")
	customer.Client.Patch(t, "/v1/me/profile", map[string]any{"full_name": "Asha Rao", "email": "asha@example.in"}).
		MustStatus(t, http.StatusOK)

	veh := customer.Client.Post(t, "/v1/me/vehicles", map[string]any{
		"model_id": testharness.ModelBrezza, "registration_number": "KA01GG2001",
		"fuel_type": "PETROL", "transmission": "MANUAL",
	}).MustStatus(t, http.StatusCreated).JSON(t)
	addr := customer.Client.Post(t, "/v1/me/addresses", map[string]any{
		"label": "Home", "line1": "HSR Layout", "pincode": "560102",
		"location": map[string]any{"lat": 12.9121, "lng": 77.6446},
	}).MustStatus(t, http.StatusCreated).JSON(t)

	day = testharness.BookableDay(0)
	slotStart = testharness.BookableStart(day, 11, 30)
	hold := customer.Client.PostIdem(t, "/v1/me/booking-holds", "", map[string]any{
		"vehicle_id": veh["id"], "address_id": addr["id"], "zone_id": testharness.ZoneSouthBLR,
		"service_ids": []string{testharness.ServiceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotStart.Add(testharness.SlotDuration).Format(time.RFC3339),
	}).MustStatus(t, http.StatusCreated).JSON(t)
	holdID := hold["id"].(string)
	original := hold["price_breakdown"].(map[string]any)
	originalTotal := original["total_paise"].(float64)

	preview := customer.Client.Post(t, "/v1/me/booking-holds/"+holdID+"/coupon-preview", map[string]any{
		"coupon_code": code,
	}).MustStatus(t, http.StatusOK).JSON(t)
	previewPrice := preview["price_breakdown"].(map[string]any)
	if previewPrice["discount_paise"].(float64) != 20000 {
		t.Fatalf("preview discount = %v", previewPrice["discount_paise"])
	}

	booking := customer.Client.PostIdem(t, "/v1/me/bookings", "", map[string]any{
		"hold_id": holdID, "coupon_code": code,
	}).MustStatus(t, http.StatusCreated).JSON(t)
	price := booking["price_breakdown"].(map[string]any)
	if price["discount_paise"].(float64) != 20000 {
		t.Fatalf("confirmed discount = %v", price["discount_paise"])
	}
	if price["total_paise"].(float64) >= originalTotal {
		t.Fatalf("coupon did not reduce total: %v vs %v", price["total_paise"], originalTotal)
	}
	bookingID := booking["id"].(string)

	if n := env.Count(t, `
		SELECT count(*) FROM notification_deliveries d
		JOIN notifications n ON n.id = d.notification_id
		WHERE n.template_key = 'BOOKING_CONFIRMED' AND d.channel = 'EMAIL' AND d.status = 'SENT'
	`); n != 1 {
		t.Fatalf("expected booking confirmation email delivery, got %d", n)
	}
	if n := env.Count(t, `SELECT count(*) FROM sandbox_outbox WHERE capability = 'EMAIL' AND recipient = $1`, "asha@example.in"); n < 2 {
		t.Fatalf("expected booking email in sandbox mailbox, got %d", n)
	}

	customer.Client.Post(t, "/v1/me/bookings/"+bookingID+"/feedback", map[string]any{
		"rating": 5, "comment": "On time.",
	}).MustProblem(t, http.StatusConflict, "VERSION_CONFLICT")

	if _, err := env.Pool.Exec(context.Background(), `UPDATE bookings SET stage = 'PAYMENT_COMPLETED' WHERE id = $1`, bookingID); err != nil {
		t.Fatal(err)
	}
	reviewable := customer.Client.Get(t, "/v1/me/reviewable-bookings").MustStatus(t, http.StatusOK).JSON(t)
	items := reviewable["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 reviewable booking, got %+v", reviewable)
	}
	created := customer.Client.Post(t, "/v1/me/bookings/"+bookingID+"/feedback", map[string]any{
		"rating": 5, "comment": "On time.",
	}).MustStatus(t, http.StatusCreated).JSON(t)
	if created["comment"] != "On time." {
		t.Fatalf("review was edited: %+v", created)
	}

	published := anon.Get(t, "/v1/public/reviews").MustStatus(t, http.StatusOK).JSON(t)
	if published["published_count"].(float64) != 1 {
		t.Fatalf("expected 1 published review, got %+v", published)
	}
	pubItems := published["items"].([]any)
	row := pubItems[0].(map[string]any)
	if row["display_name"] != "Asha R." || row["comment"] != "On time." || row["verified_booking"] != true {
		t.Fatalf("unexpected public review: %+v", row)
	}

	empty := env.AnonClient().Get(t, "/v1/public/reviews")
	_ = empty
}

func TestMechanicCompleteMarksServiceCompleted(t *testing.T) {
	t.Parallel()
	env := testharness.NewEnv(t)
	customer := env.NewCustomer(t, "+919811133301")
	staff := env.NewStaff(t, "+919811133302")
	mechanic := env.NewMechanic(t, "+919811133303")

	veh := customer.Client.Post(t, "/v1/me/vehicles", map[string]any{
		"model_id": testharness.ModelBrezza, "registration_number": "KA01GG2002",
		"fuel_type": "PETROL", "transmission": "MANUAL",
	}).MustStatus(t, http.StatusCreated).JSON(t)
	addr := customer.Client.Post(t, "/v1/me/addresses", map[string]any{
		"label": "Home", "line1": "HSR Layout", "pincode": "560102",
		"location": map[string]any{"lat": 12.9121, "lng": 77.6446},
	}).MustStatus(t, http.StatusCreated).JSON(t)
	day := testharness.BookableDay(0)
	slotStart := testharness.BookableStart(day, 16, 0)
	hold := customer.Client.PostIdem(t, "/v1/me/booking-holds", "", map[string]any{
		"vehicle_id": veh["id"], "address_id": addr["id"], "zone_id": testharness.ZoneSouthBLR,
		"service_ids": []string{testharness.ServiceBasic},
		"slot_start":  slotStart.Format(time.RFC3339),
		"slot_end":    slotStart.Add(testharness.SlotDuration).Format(time.RFC3339),
	}).MustStatus(t, http.StatusCreated).JSON(t)
	booking := customer.Client.PostIdem(t, "/v1/me/bookings", "", map[string]any{"hold_id": hold["id"]}).
		MustStatus(t, http.StatusCreated).JSON(t)
	bookingID := booking["id"].(string)
	assigned := staff.Client.PostIdem(t, "/v1/ops/bookings/"+bookingID+"/assign", "", map[string]any{
		"mechanic_id": mechanic.MechanicID,
	}).MustStatus(t, http.StatusCreated).JSON(t)
	assignmentID := assigned["id"].(string)
	mechanic.Client.PostIdem(t, "/v1/mechanic/jobs/"+assignmentID+"/accept", "", map[string]any{}).MustStatus(t, http.StatusOK)
	done := mechanic.Client.Post(t, "/v1/mechanic/jobs/"+assignmentID+"/complete", map[string]any{}).
		MustStatus(t, http.StatusOK).JSON(t)
	if done["stage"] != "SERVICE_COMPLETED" || done["status"] != "COMPLETED" {
		t.Fatalf("unexpected complete payload: %+v", done)
	}
	got := customer.Client.Get(t, "/v1/me/bookings/"+bookingID).MustStatus(t, http.StatusOK).JSON(t)
	if got["stage"] != "SERVICE_COMPLETED" {
		t.Fatalf("booking stage = %v", got["stage"])
	}
	customer.Client.Post(t, "/v1/me/bookings/"+bookingID+"/feedback", map[string]any{"rating": 4}).
		MustProblem(t, http.StatusConflict, "VERSION_CONFLICT")
}
