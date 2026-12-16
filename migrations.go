package mobilepass

import (
	"context"
	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var Migrations = []db.Migration{
	{Name: "2026_12_16_000001_create_mobile_passes", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "mobile_passes", func(t *schema.Blueprint) {
			t.UUID("id").Primary()
			t.String("pass_serial").Unique()
			t.String("type")
			t.String("platform")
			t.String("builder_name")
			t.JSON("content")
			t.JSON("images")
			t.JSON("locales")
			t.String("download_name").Nullable()
			t.String("model_type").Nullable()
			t.String("model_id").Nullable()
			t.Timestamp("expired_at").Nullable()
			t.Timestamps()
			t.Index("model_type", "model_id")
		})
	}},
	{Name: "2026_12_16_000002_create_apple_mobile_pass_devices", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "apple_mobile_pass_devices", func(t *schema.Blueprint) {
			t.String("id").Primary()
			t.String("push_token")
			t.Timestamps()
		})
	}},
	{Name: "2026_12_16_000003_create_apple_mobile_pass_registrations", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "apple_mobile_pass_registrations", func(t *schema.Blueprint) {
			t.UUID("id").Primary()
			t.String("device_id")
			t.String("pass_type_id")
			t.UUID("mobile_pass_id")
			t.Foreign("device_id").References("apple_mobile_pass_devices", "id").CascadeOnDelete()
			t.Foreign("mobile_pass_id").References("mobile_passes", "id").CascadeOnDelete()
			t.Unique("device_id", "mobile_pass_id")
			t.Index("device_id", "pass_type_id")
			t.Timestamps()
		})
	}},
	{Name: "2026_12_16_000004_create_apple_mobile_pass_personalizations", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "apple_mobile_pass_personalizations", func(t *schema.Blueprint) {
			t.UUID("id").Primary()
			t.UUID("mobile_pass_id").Unique()
			t.Foreign("mobile_pass_id").References("mobile_passes", "id").CascadeOnDelete()
			t.String("description")
			t.JSON("required_fields")
			t.Text("terms_and_conditions").Nullable()
			t.Text("personalization_token").Nullable()
			t.JSON("submitted_info")
			t.Timestamp("personalized_at").Nullable()
			t.Timestamps()
		})
	}},
	{Name: "2026_12_16_000005_create_mobile_pass_google_events", Run: func(ctx context.Context) error {
		return schema.Create(ctx, "mobile_pass_google_events", func(t *schema.Blueprint) {
			t.UUID("id").Primary()
			t.UUID("mobile_pass_id")
			t.Foreign("mobile_pass_id").References("mobile_passes", "id").CascadeOnDelete()
			t.String("event_type")
			t.Timestamp("received_at")
			t.JSON("raw_payload")
			t.Timestamps()
			t.Index("mobile_pass_id", "received_at")
		})
	}},
}
