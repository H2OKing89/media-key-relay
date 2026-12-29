package main

import (
	"errors"
	"net/http"

	"github.com/H2OKing89/media-key-relay/internal/provider"
)

// problem is one way a session can fail: the protocol's error_code and a fixed
// sentence for the person running the download. audible-rs shows the sentence
// instead of the code, so message includes both.
//
// The sentences are constants. Never build one from a path, a setting's value,
// a system error or anything the provider sent.
type problem struct{ code, text string }

func (p *problem) message() string { return p.text + " (" + p.code + ")" }

func (p *problem) Error() string { return p.message() }

func configurationProblem(text string) *problem {
	return &problem{"helper_configuration_error", text}
}

var (
	// Setup, before the configuration file is read.
	problemPlatform    = configurationProblem("this relay cannot load its configuration safely on this operating system")
	problemDiagnostics = configurationProblem("WIDEVINE_HELPER_DIAGNOSTICS_DIR is set but cannot be used; unset it, or on Linux use a private folder you own with fewer than 1024 files")

	// The configuration file.
	problemConfigUnset       = configurationProblem("WIDEVINE_HELPER_CONFIG is not set in the registered relay command")
	problemConfigMissing     = configurationProblem("the config file was not found; check its path and file name")
	problemConfigSymlink     = configurationProblem("the config file is a symbolic link; use a regular file")
	problemConfigNotFile     = configurationProblem("the config path is not a regular file")
	problemConfigPermissions = configurationProblem("other users have permissions on the config file; run chmod 600 on it, or on Windows remove their access in its Security settings")
	problemConfigUnreadable  = configurationProblem("the config file cannot be opened; check that you own it, can read it (chmod 600) and can enter its folders")
	problemConfigTooLarge    = configurationProblem("the config file cannot be read or is larger than 64 KiB")
	problemConfigJSON        = configurationProblem("the config file is not valid JSON, or repeats or miscapitalizes a setting")
	problemConfigFields      = configurationProblem("the config file has an unknown setting or a value of the wrong type")
	problemConfigCertificate = configurationProblem("service_certificate_b64 is missing, too large or not valid base64")
	problemConfigScheme      = configurationProblem("scheme must be ChromeCDM, Widevine, L1, L2 or L3")
	problemAPIKeyMissing     = configurationProblem("api_key is missing or empty")
	problemAPIKeyInvalid     = configurationProblem("api_key is too long or has characters that cannot be sent; paste it again")
	problemService           = configurationProblem("service is too long")
	problemServiceRequired   = configurationProblem("schemes L1 and L2 need both service and service_certificate_b64")
	problemConfigOther       = configurationProblem("the configuration is not usable")

	// Messages from audible-rs.
	problemCheck   = &problem{"invalid_request", "the first message was not a Widevine check"}
	problemStart   = &problem{"invalid_request", "the title request or its PSSH data failed the relay's checks"}
	problemLicense = &problem{"invalid_request", "the license response failed the relay's checks"}
	problemMessage = &problem{"invalid_request", "the relay could not use a message from audible-rs"}

	// The provider exchange.
	problemKeyRefused  = configurationProblem("the provider rejected the API key; check api_key in the config file")
	problemNetwork     = &problem{"provider_unavailable", "the provider could not be reached or did not answer in time; try again later"}
	problemRateLimited = &problem{"provider_unavailable", "the provider is limiting requests (HTTP 429); wait before trying again"}
	problemServer      = &problem{"provider_unavailable", "the provider answered with a server error, redirect or timeout; try again later"}
	problemInterrupted = &problem{"provider_unavailable", "the provider call was interrupted"}
	problemForbidden   = &problem{"provider_rejected", "the provider refused the request (HTTP 403); check what your provider account allows"}
	problemRejected    = &problem{"provider_rejected", "the provider rejected the request"}
	problemResponse    = &problem{"invalid_provider_response", "the provider's reply could not be used"}
)

// configProblem names the setting behind an error from provider.New.
func configProblem(e error) *problem {
	switch {
	case errors.Is(e, provider.ErrAPIKeyMissing):
		return problemAPIKeyMissing
	case errors.Is(e, provider.ErrAPIKeyInvalid):
		return problemAPIKeyInvalid
	case errors.Is(e, provider.ErrScheme):
		return problemConfigScheme
	case errors.Is(e, provider.ErrServiceTooLong):
		return problemService
	case errors.Is(e, provider.ErrCertificate):
		return problemConfigCertificate
	case errors.Is(e, provider.ErrServiceRequired):
		return problemServiceRequired
	default:
		return problemConfigOther
	}
}

// providerProblem describes a failed provider call. status is the non-200 HTTP
// status, or 0; only its range selects a sentence.
func providerProblem(e error, status int) *problem {
	switch code(e) {
	case "helper_configuration_error":
		if status == http.StatusUnauthorized {
			return problemKeyRefused
		}
		return problemConfigOther
	case "invalid_request":
		return problemMessage
	case "provider_unavailable":
		switch {
		case status == http.StatusTooManyRequests:
			return problemRateLimited
		case status != 0:
			return problemServer
		}
		return problemNetwork
	case "provider_rejected":
		if status == http.StatusForbidden {
			return problemForbidden
		}
		return problemRejected
	default:
		return problemResponse
	}
}
