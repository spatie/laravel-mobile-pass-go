package mobilepass

import (
	"crypto/subtle"
	"io"
	"net/http"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func (s *Service) routes(route *routing.Router) {
	prefix := s.Config.RoutePrefix
	registration := prefix + "/devices/{deviceId}/registrations/{passTypeId}/{passSerial}"
	pass := prefix + "/passes/{passTypeId}/{passSerial}"
	route.Post(registration, s.register)
	route.Delete(registration, s.unregister)
	route.Get(pass, s.latest)
	route.Post(pass+"/personalize", s.personalize)
	route.Get(prefix+"/devices/{deviceId}/registrations/{passTypeId}", s.serials)
	route.Post(prefix+"/log", func(r *web.Request) *web.Response {
		input, err := r.Bind[struct {
			Logs []string `json:"logs"`
		}]()
		if err != nil {
			return web.Abort(400)
		}
		if err = event.Dispatch(r, AppleMobilePassLogsReceived{input.Logs}); err != nil {
			return web.Fail(err)
		}
		return web.NoContent().WithStatus(200)
	})
	route.Get(prefix+"/apple/{mobilePass}/download", func(r *web.Request) *web.Response {
		if !r.HasValidSignature() {
			return web.Abort(403)
		}
		pass, err := Find(r, r.PathValue("mobilePass"))
		if err != nil {
			return web.Fail(err)
		}
		if pass.Platform != Apple {
			return web.Abort(404)
		}
		return pass.Response(r)
	}).Name("mobile-pass.apple.download")
	route.Post(prefix+"/google/callbacks", func(r *web.Request) *web.Response {
		data, err := io.ReadAll(io.LimitReader(r.Body, 1<<20+1))
		if err != nil || len(data) > 1<<20 {
			return web.Abort(400)
		}
		claims, err := VerifyGoogleCallback(r, data)
		if err != nil {
			return web.Abort(401)
		}
		if err = s.Config.Actions.HandleGoogleCallback(r, claims); err != nil {
			return web.Fail(err)
		}
		return web.NoContent().WithStatus(200)
	})
}

func (s *Service) authorizedPass(r *web.Request) (MobilePass, *web.Response) {
	pass, err := s.Config.Models.Passes.First(r, db.Values{"pass_serial": r.PathValue("passSerial"), "platform": Apple})
	if err != nil {
		return pass, web.Fail(err)
	}
	if pass.Content.V["passTypeIdentifier"] != r.PathValue("passTypeId") {
		return pass, web.Abort(404)
	}
	secret := s.Config.Apple.WebServiceSecret
	if secret == "" {
		return pass, web.Abort(401)
	}
	token := secret
	if s.Config.Apple.PerPassTokens {
		token = authenticationToken(pass.PassSerial, secret, config.From(r).App.Key)
		if s.Config.Apple.AcceptSharedSecret && pass.Content.V["authenticationToken"] == secret && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("ApplePass "+secret)) == 1 {
			return pass, nil
		}
	}
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("ApplePass "+token)) != 1 {
		return pass, web.Abort(401)
	}
	return pass, nil
}
func (s *Service) register(r *web.Request) *web.Response {
	pass, response := s.authorizedPass(r)
	if response != nil {
		return response
	}
	input, err := r.Bind[struct {
		PushToken string `json:"pushToken"`
	}]()
	if err != nil || input.PushToken == "" {
		return web.Abort(422)
	}
	created, err := s.Config.Actions.RegisterDevice(r, &pass, r.PathValue("deviceId"), input.PushToken)
	if err != nil {
		return web.Fail(err)
	}
	status := 200
	if created {
		status = 201
	}
	return web.NoContent().WithStatus(status)
}
func (s *Service) unregister(r *web.Request) *web.Response {
	pass, response := s.authorizedPass(r)
	if response != nil {
		return response
	}
	if err := s.Config.Actions.UnregisterDevice(r, &pass, r.PathValue("deviceId")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent().WithStatus(200)
}
func (s *Service) latest(r *web.Request) *web.Response {
	pass, response := s.authorizedPass(r)
	if response != nil {
		return response
	}
	if since, err := http.ParseTime(r.Header.Get("If-Modified-Since")); err == nil && !pass.UpdatedAt.Truncate(time.Second).After(since) {
		return web.NoContent().WithStatus(304)
	}
	data, err := pass.Generate(r)
	if err != nil {
		return web.Fail(err)
	}
	return (&web.Response{Body: data, Status: 200, Header: http.Header{}}).WithHeader("Content-Type", PassMIME).WithHeader("Last-Modified", pass.UpdatedAt.UTC().Format(http.TimeFormat))
}
func (s *Service) personalize(r *web.Request) *web.Response {
	pass, response := s.authorizedPass(r)
	if response != nil {
		return response
	}
	input, err := r.Bind[struct {
		Token string  `json:"personalizationToken"`
		Info  Payload `json:"requiredPersonalizationInfo"`
	}]()
	if err != nil || input.Token == "" || input.Info == nil {
		return web.Abort(422)
	}
	data, err := s.Config.Actions.Personalize(r, &pass, input.Token, input.Info)
	if err != nil {
		return web.Fail(err)
	}
	return (&web.Response{Body: data, Status: 200, Header: http.Header{}}).WithHeader("Content-Type", "application/octet-stream")
}
func (s *Service) serials(r *web.Request) *web.Response {
	registrations, err := s.Config.Models.Registrations.All(r, db.Values{"device_id": r.PathValue("deviceId"), "pass_type_id": r.PathValue("passTypeId")})
	if err != nil {
		return web.Fail(err)
	}
	var since time.Time
	if value := r.URL.Query().Get("passesUpdatedSince"); value != "" {
		since, err = time.Parse(time.RFC3339Nano, value)
		if err != nil {
			return web.Abort(422)
		}
	}
	serials := []string{}
	var latest time.Time
	for _, registration := range registrations {
		pass, err := Find(r, registration.MobilePassID)
		if err != nil {
			return web.Fail(err)
		}
		if !pass.UpdatedAt.After(since) {
			continue
		}
		serials = append(serials, pass.PassSerial)
		if pass.UpdatedAt.After(latest) {
			latest = pass.UpdatedAt
		}
	}
	if len(serials) == 0 {
		return web.NoContent()
	}
	return web.JSON(Payload{"lastUpdated": latest.UTC().Format(time.RFC3339Nano), "serialNumbers": serials})
}
