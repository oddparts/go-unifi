// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type GuestAccess struct {
	BaseSetting

	AllowedSubnet           *string `json:"allowed_subnet_,omitempty"`
	Auth                    *string `json:"auth,omitempty"`     // none|hotspot|custom
	AuthUrl                 *string `json:"auth_url,omitempty"` // ^[^\x00-\x1F\x7F]*$
	AuthorizeLoginid        *string `json:"x_authorize_loginid,omitempty"`
	AuthorizeTransactionkey *string `json:"x_authorize_transactionkey,omitempty"`
	AuthorizeUseSandbox     *bool   `json:"authorize_use_sandbox"`
	CustomIP                *string `json:"custom_ip"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	// Only on UniFi Network 11.1.61 and later.
	DataLimitSlowdownEnabled *bool   `json:"data_limit_slowdown_enabled"`
	EcEnabled                *bool   `json:"ec_enabled"`
	Expire                   *string `json:"expire,omitempty"`        // [\d]+|custom
	ExpireNumber             *int64  `json:"expire_number,omitempty"` // ^[1-9][0-9]{0,5}|1000000$
	ExpireUnit               *int64  `json:"expire_unit,omitempty"`   // 1|60|1440
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationCustomFields []SettingGuestAccessExternalAuthorizationCustomFields `json:"external_authorization_custom_fields,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationEnabled *bool `json:"external_authorization_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationFirstNameEnabled *bool `json:"external_authorization_first_name_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationLastNameEnabled *bool `json:"external_authorization_last_name_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationRoomNumberEnabled *bool `json:"external_authorization_room_number_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationSecret *string `json:"x_external_authorization_secret"` // ^whsec_[A-Za-z0-9_-]{32,64}$|^$
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationTimeoutMessage *string `json:"external_authorization_timeout_message,omitempty"` // ^[^\x00-\x1F\x7F]{0,500}$
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationTimeoutSeconds *int64 `json:"external_authorization_timeout_seconds,omitempty"` // ^([5-9]|[1-5][0-9]|60)$
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationUrl *string `json:"x_external_authorization_url"` // ^https://[^\x00-\x20\x7F]{1,2000}$|^$
	FacebookAppID            *string `json:"facebook_app_id,omitempty"`
	FacebookAppSecret        *string `json:"x_facebook_app_secret,omitempty"`
	FacebookEnabled          *bool   `json:"facebook_enabled"`
	FacebookScopeEmail       *bool   `json:"facebook_scope_email"`
	Gateway                  *string `json:"gateway,omitempty"` // paypal|stripe|authorize|quickpay|merchantwarrior|ippay
	GoogleClientID           *string `json:"google_client_id,omitempty"`
	GoogleClientSecret       *string `json:"x_google_client_secret,omitempty"`
	GoogleDomain             *string `json:"google_domain,omitempty"`
	GoogleEnabled            *bool   `json:"google_enabled"`
	GoogleScopeEmail         *bool   `json:"google_scope_email"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookConsentRequired *bool `json:"guest_data_webhook_consent_required"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookEnabled *bool `json:"guest_data_webhook_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookSecret *string `json:"x_guest_data_webhook_secret"` // ^whsec_[A-Za-z0-9_-]{32,64}$|^$
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookSigningEnabled *bool `json:"guest_data_webhook_signing_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookUrl          *string `json:"x_guest_data_webhook_url"` // ^https://[^\x00-\x20\x7F]{1,2000}$|^$
	IPpayTerminalid              *string `json:"x_ippay_terminalid,omitempty"`
	IPpayUseSandbox              *bool   `json:"ippay_use_sandbox"`
	MerchantwarriorApikey        *string `json:"x_merchantwarrior_apikey,omitempty"`
	MerchantwarriorApipassphrase *string `json:"x_merchantwarrior_apipassphrase,omitempty"`
	MerchantwarriorMerchantuuid  *string `json:"x_merchantwarrior_merchantuuid,omitempty"`
	MerchantwarriorUseSandbox    *bool   `json:"merchantwarrior_use_sandbox"`
	Password                     *string `json:"x_password,omitempty"`
	PasswordEnabled              *bool   `json:"password_enabled"`
	PaymentEnabled               *bool   `json:"payment_enabled"`
	PaypalPassword               *string `json:"x_paypal_password,omitempty"`
	PaypalSignature              *string `json:"x_paypal_signature,omitempty"`
	PaypalUseSandbox             *bool   `json:"paypal_use_sandbox"`
	PaypalUsername               *string `json:"x_paypal_username,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordChangeEnabled *bool `json:"personal_wifi_password_change_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordEnabled *bool `json:"personal_wifi_password_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordIsolateGuests *bool `json:"personal_wifi_password_isolate_guests"`
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordNetworkID *string `json:"personal_wifi_password_network_id"` // ^[0-9a-fA-F-]{24,36}$|^$
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordWLANID *string `json:"personal_wifi_password_wlan_id"` // ^[0-9a-fA-F-]{24,36}$|^$
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordWebhookEnabled *bool   `json:"personal_wifi_password_webhook_enabled"`
	PortalCustomized                   *bool   `json:"portal_customized"`
	PortalCustomizedAuthenticationText *string `json:"portal_customized_authentication_text,omitempty"`
	PortalCustomizedBgColor            *string `json:"portal_customized_bg_color"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedBgImageEnabled     *bool   `json:"portal_customized_bg_image_enabled"`
	PortalCustomizedBgImageFilename    *string `json:"portal_customized_bg_image_filename,omitempty"`
	PortalCustomizedBgImageTile        *bool   `json:"portal_customized_bg_image_tile"`
	PortalCustomizedBgType             *string `json:"portal_customized_bg_type,omitempty"`     // color|image|gallery
	PortalCustomizedBoxColor           *string `json:"portal_customized_box_color"`             // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedBoxLinkColor       *string `json:"portal_customized_box_link_color"`        // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedBoxOpacity         *int64  `json:"portal_customized_box_opacity,omitempty"` // ^[1-9][0-9]?$|^100$|^$
	PortalCustomizedBoxRADIUS          *int64  `json:"portal_customized_box_radius,omitempty"`  // [0-9]|[1-4][0-9]|50
	PortalCustomizedBoxTextColor       *string `json:"portal_customized_box_text_color"`        // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedButtonColor        *string `json:"portal_customized_button_color"`          // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedButtonText         *string `json:"portal_customized_button_text,omitempty"`
	PortalCustomizedButtonTextColor    *string `json:"portal_customized_button_text_color"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	// Only on UniFi Network 11.1.61 and later.
	PortalCustomizedCollectEmailEnabled *bool    `json:"portal_customized_collect_email_enabled"`
	PortalCustomizedLanguages           []string `json:"portal_customized_languages,omitempty"` // ^[a-z]{2}([_-][a-zA-Z]{2,4})*$
	PortalCustomizedLinkColor           *string  `json:"portal_customized_link_color"`          // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedLogoEnabled         *bool    `json:"portal_customized_logo_enabled"`
	PortalCustomizedLogoFilename        *string  `json:"portal_customized_logo_filename,omitempty"`
	PortalCustomizedLogoPosition        *string  `json:"portal_customized_logo_position,omitempty"` // left|center|right
	PortalCustomizedLogoSize            *int64   `json:"portal_customized_logo_size,omitempty"`     // 6[4-9]|[7-9][0-9]|1[0-8][0-9]|19[0-2]
	// Only on UniFi Network 11.1.61 and later.
	PortalCustomizedMarketingOptInEnabled *bool `json:"portal_customized_marketing_opt_in_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	PortalCustomizedPoweredByEnabled       *bool    `json:"portal_customized_powered_by_enabled"`
	PortalCustomizedSuccessText            *string  `json:"portal_customized_success_text,omitempty"`
	PortalCustomizedTextColor              *string  `json:"portal_customized_text_color"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedTitle                  *string  `json:"portal_customized_title,omitempty"`
	PortalCustomizedTos                    *string  `json:"portal_customized_tos,omitempty"`
	PortalCustomizedTosEnabled             *bool    `json:"portal_customized_tos_enabled"`
	PortalCustomizedUnsplashAuthorName     *string  `json:"portal_customized_unsplash_author_name,omitempty"`
	PortalCustomizedUnsplashAuthorUsername *string  `json:"portal_customized_unsplash_author_username,omitempty"`
	PortalCustomizedWelcomeText            *string  `json:"portal_customized_welcome_text,omitempty"`
	PortalCustomizedWelcomeTextEnabled     *bool    `json:"portal_customized_welcome_text_enabled"`
	PortalCustomizedWelcomeTextPosition    *string  `json:"portal_customized_welcome_text_position,omitempty"` // under_logo|above_boxes
	PortalEnabled                          *bool    `json:"portal_enabled"`
	PortalHostname                         *string  `json:"portal_hostname"` // ^[a-zA-Z0-9.-]+$|^$
	PortalUseHostname                      *bool    `json:"portal_use_hostname"`
	QuickpayAgreementid                    *string  `json:"x_quickpay_agreementid,omitempty"`
	QuickpayApikey                         *string  `json:"x_quickpay_apikey,omitempty"`
	QuickpayMerchantid                     *string  `json:"x_quickpay_merchantid,omitempty"`
	QuickpayTestmode                       *bool    `json:"quickpay_testmode"`
	RADIUSAuthType                         *string  `json:"radius_auth_type,omitempty"` // chap|mschapv2
	RADIUSDisconnectEnabled                *bool    `json:"radius_disconnect_enabled"`
	RADIUSDisconnectPort                   *int64   `json:"radius_disconnect_port,omitempty"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	RADIUSEnabled                          *bool    `json:"radius_enabled"`
	RADIUSProfileID                        *string  `json:"radiusprofile_id,omitempty"`
	RedirectEnabled                        *bool    `json:"redirect_enabled"`
	RedirectHttps                          *bool    `json:"redirect_https"`
	RedirectToHttps                        *bool    `json:"redirect_to_https"`
	RedirectUrl                            *string  `json:"redirect_url,omitempty"`
	RestrictedDNSEnabled                   *bool    `json:"restricted_dns_enabled"`
	RestrictedDNSServers                   []string `json:"restricted_dns_servers,omitempty"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	RestrictedSubnet                       *string  `json:"restricted_subnet_,omitempty"`
	StripeApiKey                           *string  `json:"x_stripe_api_key,omitempty"`
	VoucherCustomized                      *bool    `json:"voucher_customized"`
	VoucherEnabled                         *bool    `json:"voucher_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	WalledGardenLinkEnabled *bool `json:"walled_garden_link_enabled"`
	// Only on UniFi Network 11.1.61 and later.
	WalledGardenLinkText *string `json:"walled_garden_link_text,omitempty"` // ^[^\x00-\x1F\x7F]{0,100}$
	// Only on UniFi Network 11.1.61 and later.
	WalledGardenLinkUrl *string `json:"walled_garden_link_url,omitempty"` // ^[^\x00-\x1F\x7F]{0,2048}$
	WechatAppID         *string `json:"wechat_app_id,omitempty"`
	WechatAppSecret     *string `json:"x_wechat_app_secret,omitempty"`
	WechatEnabled       *bool   `json:"wechat_enabled"`
	WechatSecretKey     *string `json:"x_wechat_secret_key,omitempty"`
	WechatShopID        *string `json:"wechat_shop_id,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src GuestAccess) MarshalJSON() ([]byte, error) {
	type Alias GuestAccess
	src.AllowedSubnet = nonZero(src.AllowedSubnet)
	src.Auth = nonZero(src.Auth)
	src.AuthUrl = nonZero(src.AuthUrl)
	src.AuthorizeLoginid = nonZero(src.AuthorizeLoginid)
	src.AuthorizeTransactionkey = nonZero(src.AuthorizeTransactionkey)
	src.AuthorizeUseSandbox = orZero(src.AuthorizeUseSandbox)
	src.CustomIP = orZero(src.CustomIP)
	src.DataLimitSlowdownEnabled = orZero(src.DataLimitSlowdownEnabled)
	src.EcEnabled = orZero(src.EcEnabled)
	src.Expire = nonZero(src.Expire)
	src.ExternalAuthorizationEnabled = orZero(src.ExternalAuthorizationEnabled)
	src.ExternalAuthorizationFirstNameEnabled = orZero(src.ExternalAuthorizationFirstNameEnabled)
	src.ExternalAuthorizationLastNameEnabled = orZero(src.ExternalAuthorizationLastNameEnabled)
	src.ExternalAuthorizationRoomNumberEnabled = orZero(src.ExternalAuthorizationRoomNumberEnabled)
	src.ExternalAuthorizationSecret = orZero(src.ExternalAuthorizationSecret)
	src.ExternalAuthorizationTimeoutMessage = nonZero(src.ExternalAuthorizationTimeoutMessage)
	src.ExternalAuthorizationUrl = orZero(src.ExternalAuthorizationUrl)
	src.FacebookAppID = nonZero(src.FacebookAppID)
	src.FacebookAppSecret = nonZero(src.FacebookAppSecret)
	src.FacebookEnabled = orZero(src.FacebookEnabled)
	src.FacebookScopeEmail = orZero(src.FacebookScopeEmail)
	src.Gateway = nonZero(src.Gateway)
	src.GoogleClientID = nonZero(src.GoogleClientID)
	src.GoogleClientSecret = nonZero(src.GoogleClientSecret)
	src.GoogleDomain = nonZero(src.GoogleDomain)
	src.GoogleEnabled = orZero(src.GoogleEnabled)
	src.GoogleScopeEmail = orZero(src.GoogleScopeEmail)
	src.GuestDataWebhookConsentRequired = orZero(src.GuestDataWebhookConsentRequired)
	src.GuestDataWebhookEnabled = orZero(src.GuestDataWebhookEnabled)
	src.GuestDataWebhookSecret = orZero(src.GuestDataWebhookSecret)
	src.GuestDataWebhookSigningEnabled = orZero(src.GuestDataWebhookSigningEnabled)
	src.GuestDataWebhookUrl = orZero(src.GuestDataWebhookUrl)
	src.IPpayTerminalid = nonZero(src.IPpayTerminalid)
	src.IPpayUseSandbox = orZero(src.IPpayUseSandbox)
	src.MerchantwarriorApikey = nonZero(src.MerchantwarriorApikey)
	src.MerchantwarriorApipassphrase = nonZero(src.MerchantwarriorApipassphrase)
	src.MerchantwarriorMerchantuuid = nonZero(src.MerchantwarriorMerchantuuid)
	src.MerchantwarriorUseSandbox = orZero(src.MerchantwarriorUseSandbox)
	src.Password = nonZero(src.Password)
	src.PasswordEnabled = orZero(src.PasswordEnabled)
	src.PaymentEnabled = orZero(src.PaymentEnabled)
	src.PaypalPassword = nonZero(src.PaypalPassword)
	src.PaypalSignature = nonZero(src.PaypalSignature)
	src.PaypalUseSandbox = orZero(src.PaypalUseSandbox)
	src.PaypalUsername = nonZero(src.PaypalUsername)
	src.PersonalWifiPasswordChangeEnabled = orZero(src.PersonalWifiPasswordChangeEnabled)
	src.PersonalWifiPasswordEnabled = orZero(src.PersonalWifiPasswordEnabled)
	src.PersonalWifiPasswordIsolateGuests = orZero(src.PersonalWifiPasswordIsolateGuests)
	src.PersonalWifiPasswordNetworkID = orZero(src.PersonalWifiPasswordNetworkID)
	src.PersonalWifiPasswordWLANID = orZero(src.PersonalWifiPasswordWLANID)
	src.PersonalWifiPasswordWebhookEnabled = orZero(src.PersonalWifiPasswordWebhookEnabled)
	src.PortalCustomized = orZero(src.PortalCustomized)
	src.PortalCustomizedAuthenticationText = nonZero(src.PortalCustomizedAuthenticationText)
	src.PortalCustomizedBgColor = orZero(src.PortalCustomizedBgColor)
	src.PortalCustomizedBgImageEnabled = orZero(src.PortalCustomizedBgImageEnabled)
	src.PortalCustomizedBgImageFilename = nonZero(src.PortalCustomizedBgImageFilename)
	src.PortalCustomizedBgImageTile = orZero(src.PortalCustomizedBgImageTile)
	src.PortalCustomizedBgType = nonZero(src.PortalCustomizedBgType)
	src.PortalCustomizedBoxColor = orZero(src.PortalCustomizedBoxColor)
	src.PortalCustomizedBoxLinkColor = orZero(src.PortalCustomizedBoxLinkColor)
	src.PortalCustomizedBoxTextColor = orZero(src.PortalCustomizedBoxTextColor)
	src.PortalCustomizedButtonColor = orZero(src.PortalCustomizedButtonColor)
	src.PortalCustomizedButtonText = nonZero(src.PortalCustomizedButtonText)
	src.PortalCustomizedButtonTextColor = orZero(src.PortalCustomizedButtonTextColor)
	src.PortalCustomizedCollectEmailEnabled = orZero(src.PortalCustomizedCollectEmailEnabled)
	src.PortalCustomizedLinkColor = orZero(src.PortalCustomizedLinkColor)
	src.PortalCustomizedLogoEnabled = orZero(src.PortalCustomizedLogoEnabled)
	src.PortalCustomizedLogoFilename = nonZero(src.PortalCustomizedLogoFilename)
	src.PortalCustomizedLogoPosition = nonZero(src.PortalCustomizedLogoPosition)
	src.PortalCustomizedMarketingOptInEnabled = orZero(src.PortalCustomizedMarketingOptInEnabled)
	src.PortalCustomizedPoweredByEnabled = orZero(src.PortalCustomizedPoweredByEnabled)
	src.PortalCustomizedSuccessText = nonZero(src.PortalCustomizedSuccessText)
	src.PortalCustomizedTextColor = orZero(src.PortalCustomizedTextColor)
	src.PortalCustomizedTitle = nonZero(src.PortalCustomizedTitle)
	src.PortalCustomizedTos = nonZero(src.PortalCustomizedTos)
	src.PortalCustomizedTosEnabled = orZero(src.PortalCustomizedTosEnabled)
	src.PortalCustomizedUnsplashAuthorName = nonZero(src.PortalCustomizedUnsplashAuthorName)
	src.PortalCustomizedUnsplashAuthorUsername = nonZero(src.PortalCustomizedUnsplashAuthorUsername)
	src.PortalCustomizedWelcomeText = nonZero(src.PortalCustomizedWelcomeText)
	src.PortalCustomizedWelcomeTextEnabled = orZero(src.PortalCustomizedWelcomeTextEnabled)
	src.PortalCustomizedWelcomeTextPosition = nonZero(src.PortalCustomizedWelcomeTextPosition)
	src.PortalEnabled = orZero(src.PortalEnabled)
	src.PortalHostname = orZero(src.PortalHostname)
	src.PortalUseHostname = orZero(src.PortalUseHostname)
	src.QuickpayAgreementid = nonZero(src.QuickpayAgreementid)
	src.QuickpayApikey = nonZero(src.QuickpayApikey)
	src.QuickpayMerchantid = nonZero(src.QuickpayMerchantid)
	src.QuickpayTestmode = orZero(src.QuickpayTestmode)
	src.RADIUSAuthType = nonZero(src.RADIUSAuthType)
	src.RADIUSDisconnectEnabled = orZero(src.RADIUSDisconnectEnabled)
	src.RADIUSEnabled = orZero(src.RADIUSEnabled)
	src.RADIUSProfileID = nonZero(src.RADIUSProfileID)
	src.RedirectEnabled = orZero(src.RedirectEnabled)
	src.RedirectHttps = orZero(src.RedirectHttps)
	src.RedirectToHttps = orZero(src.RedirectToHttps)
	src.RedirectUrl = nonZero(src.RedirectUrl)
	src.RestrictedDNSEnabled = orZero(src.RestrictedDNSEnabled)
	src.RestrictedSubnet = nonZero(src.RestrictedSubnet)
	src.StripeApiKey = nonZero(src.StripeApiKey)
	src.VoucherCustomized = orZero(src.VoucherCustomized)
	src.VoucherEnabled = orZero(src.VoucherEnabled)
	src.WalledGardenLinkEnabled = orZero(src.WalledGardenLinkEnabled)
	src.WalledGardenLinkText = nonZero(src.WalledGardenLinkText)
	src.WalledGardenLinkUrl = nonZero(src.WalledGardenLinkUrl)
	src.WechatAppID = nonZero(src.WechatAppID)
	src.WechatAppSecret = nonZero(src.WechatAppSecret)
	src.WechatEnabled = orZero(src.WechatEnabled)
	src.WechatSecretKey = nonZero(src.WechatSecretKey)
	src.WechatShopID = nonZero(src.WechatShopID)
	return json.Marshal((*Alias)(&src))
}

func (dst *GuestAccess) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias GuestAccess
	aux := &struct {
		Expire                              *types.Number `json:"expire"`
		ExpireNumber                        *types.Number `json:"expire_number"`
		ExpireUnit                          *types.Number `json:"expire_unit"`
		ExternalAuthorizationTimeoutSeconds *types.Number `json:"external_authorization_timeout_seconds"`
		PortalCustomizedBoxOpacity          *types.Number `json:"portal_customized_box_opacity"`
		PortalCustomizedBoxRADIUS           *types.Number `json:"portal_customized_box_radius"`
		PortalCustomizedLogoSize            *types.Number `json:"portal_customized_logo_size"`
		RADIUSDisconnectPort                *types.Number `json:"radius_disconnect_port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	// First unmarshal base setting
	if err := json.Unmarshal(b, &dst.BaseSetting); err != nil {
		return fmt.Errorf("unable to unmarshal base setting: %w", err)
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Expire != nil {
		dst.Expire = new(aux.Expire.String())
	}
	if aux.ExpireNumber != nil {
		if val, err := aux.ExpireNumber.Int64(); err == nil {
			dst.ExpireNumber = &val
		} else if string(*aux.ExpireNumber) == "" {
			dst.ExpireNumber = new(int64)
		}
	}
	if aux.ExpireUnit != nil {
		if val, err := aux.ExpireUnit.Int64(); err == nil {
			dst.ExpireUnit = &val
		} else if string(*aux.ExpireUnit) == "" {
			dst.ExpireUnit = new(int64)
		}
	}
	if aux.ExternalAuthorizationTimeoutSeconds != nil {
		if val, err := aux.ExternalAuthorizationTimeoutSeconds.Int64(); err == nil {
			dst.ExternalAuthorizationTimeoutSeconds = &val
		} else if string(*aux.ExternalAuthorizationTimeoutSeconds) == "" {
			dst.ExternalAuthorizationTimeoutSeconds = new(int64)
		}
	}
	if aux.PortalCustomizedBoxOpacity != nil {
		if val, err := aux.PortalCustomizedBoxOpacity.Int64(); err == nil {
			dst.PortalCustomizedBoxOpacity = &val
		} else if string(*aux.PortalCustomizedBoxOpacity) == "" {
			dst.PortalCustomizedBoxOpacity = new(int64)
		}
	}
	if aux.PortalCustomizedBoxRADIUS != nil {
		if val, err := aux.PortalCustomizedBoxRADIUS.Int64(); err == nil {
			dst.PortalCustomizedBoxRADIUS = &val
		} else if string(*aux.PortalCustomizedBoxRADIUS) == "" {
			dst.PortalCustomizedBoxRADIUS = new(int64)
		}
	}
	if aux.PortalCustomizedLogoSize != nil {
		if val, err := aux.PortalCustomizedLogoSize.Int64(); err == nil {
			dst.PortalCustomizedLogoSize = &val
		} else if string(*aux.PortalCustomizedLogoSize) == "" {
			dst.PortalCustomizedLogoSize = new(int64)
		}
	}
	if aux.RADIUSDisconnectPort != nil {
		if val, err := aux.RADIUSDisconnectPort.Int64(); err == nil {
			dst.RADIUSDisconnectPort = &val
		} else if string(*aux.RADIUSDisconnectPort) == "" {
			dst.RADIUSDisconnectPort = new(int64)
		}
	}

	return nil
}

type SettingGuestAccessExternalAuthorizationCustomFields struct {
	ID       *string `json:"id,omitempty"`
	Label    *string `json:"label,omitempty"`
	Required *bool   `json:"required"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingGuestAccessExternalAuthorizationCustomFields) MarshalJSON() ([]byte, error) {
	type Alias SettingGuestAccessExternalAuthorizationCustomFields
	src.ID = nonZero(src.ID)
	src.Label = nonZero(src.Label)
	src.Required = orZero(src.Required)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingGuestAccessExternalAuthorizationCustomFields) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingGuestAccessExternalAuthorizationCustomFields")
	}
	type Alias SettingGuestAccessExternalAuthorizationCustomFields
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

// GuestAccessPatch is a partial write of GuestAccess: unset fields are not sent.
type GuestAccessPatch struct {
	AllowedSubnet           types.Opt[string] `json:"allowed_subnet_,omitzero"`
	Auth                    types.Opt[string] `json:"auth,omitzero"`     // none|hotspot|custom
	AuthUrl                 types.Opt[string] `json:"auth_url,omitzero"` // ^[^\x00-\x1F\x7F]*$
	AuthorizeLoginid        types.Opt[string] `json:"x_authorize_loginid,omitzero"`
	AuthorizeTransactionkey types.Opt[string] `json:"x_authorize_transactionkey,omitzero"`
	AuthorizeUseSandbox     types.Opt[bool]   `json:"authorize_use_sandbox,omitzero"`
	CustomIP                types.Opt[string] `json:"custom_ip,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	// Only on UniFi Network 11.1.61 and later.
	DataLimitSlowdownEnabled types.Opt[bool]   `json:"data_limit_slowdown_enabled,omitzero"`
	EcEnabled                types.Opt[bool]   `json:"ec_enabled,omitzero"`
	Expire                   types.Opt[string] `json:"expire,omitzero"`        // [\d]+|custom
	ExpireNumber             types.Opt[int64]  `json:"expire_number,omitzero"` // ^[1-9][0-9]{0,5}|1000000$
	ExpireUnit               types.Opt[int64]  `json:"expire_unit,omitzero"`   // 1|60|1440
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationCustomFields types.OptSlice[SettingGuestAccessExternalAuthorizationCustomFields] `json:"external_authorization_custom_fields,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationEnabled types.Opt[bool] `json:"external_authorization_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationFirstNameEnabled types.Opt[bool] `json:"external_authorization_first_name_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationLastNameEnabled types.Opt[bool] `json:"external_authorization_last_name_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationRoomNumberEnabled types.Opt[bool] `json:"external_authorization_room_number_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationSecret types.Opt[string] `json:"x_external_authorization_secret,omitzero"` // ^whsec_[A-Za-z0-9_-]{32,64}$|^$
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationTimeoutMessage types.Opt[string] `json:"external_authorization_timeout_message,omitzero"` // ^[^\x00-\x1F\x7F]{0,500}$
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationTimeoutSeconds types.Opt[int64] `json:"external_authorization_timeout_seconds,omitzero"` // ^([5-9]|[1-5][0-9]|60)$
	// Only on UniFi Network 11.1.61 and later.
	ExternalAuthorizationUrl types.Opt[string] `json:"x_external_authorization_url,omitzero"` // ^https://[^\x00-\x20\x7F]{1,2000}$|^$
	FacebookAppID            types.Opt[string] `json:"facebook_app_id,omitzero"`
	FacebookAppSecret        types.Opt[string] `json:"x_facebook_app_secret,omitzero"`
	FacebookEnabled          types.Opt[bool]   `json:"facebook_enabled,omitzero"`
	FacebookScopeEmail       types.Opt[bool]   `json:"facebook_scope_email,omitzero"`
	Gateway                  types.Opt[string] `json:"gateway,omitzero"` // paypal|stripe|authorize|quickpay|merchantwarrior|ippay
	GoogleClientID           types.Opt[string] `json:"google_client_id,omitzero"`
	GoogleClientSecret       types.Opt[string] `json:"x_google_client_secret,omitzero"`
	GoogleDomain             types.Opt[string] `json:"google_domain,omitzero"`
	GoogleEnabled            types.Opt[bool]   `json:"google_enabled,omitzero"`
	GoogleScopeEmail         types.Opt[bool]   `json:"google_scope_email,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookConsentRequired types.Opt[bool] `json:"guest_data_webhook_consent_required,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookEnabled types.Opt[bool] `json:"guest_data_webhook_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookSecret types.Opt[string] `json:"x_guest_data_webhook_secret,omitzero"` // ^whsec_[A-Za-z0-9_-]{32,64}$|^$
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookSigningEnabled types.Opt[bool] `json:"guest_data_webhook_signing_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	GuestDataWebhookUrl          types.Opt[string] `json:"x_guest_data_webhook_url,omitzero"` // ^https://[^\x00-\x20\x7F]{1,2000}$|^$
	IPpayTerminalid              types.Opt[string] `json:"x_ippay_terminalid,omitzero"`
	IPpayUseSandbox              types.Opt[bool]   `json:"ippay_use_sandbox,omitzero"`
	MerchantwarriorApikey        types.Opt[string] `json:"x_merchantwarrior_apikey,omitzero"`
	MerchantwarriorApipassphrase types.Opt[string] `json:"x_merchantwarrior_apipassphrase,omitzero"`
	MerchantwarriorMerchantuuid  types.Opt[string] `json:"x_merchantwarrior_merchantuuid,omitzero"`
	MerchantwarriorUseSandbox    types.Opt[bool]   `json:"merchantwarrior_use_sandbox,omitzero"`
	Password                     types.Opt[string] `json:"x_password,omitzero"`
	PasswordEnabled              types.Opt[bool]   `json:"password_enabled,omitzero"`
	PaymentEnabled               types.Opt[bool]   `json:"payment_enabled,omitzero"`
	PaypalPassword               types.Opt[string] `json:"x_paypal_password,omitzero"`
	PaypalSignature              types.Opt[string] `json:"x_paypal_signature,omitzero"`
	PaypalUseSandbox             types.Opt[bool]   `json:"paypal_use_sandbox,omitzero"`
	PaypalUsername               types.Opt[string] `json:"x_paypal_username,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordChangeEnabled types.Opt[bool] `json:"personal_wifi_password_change_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordEnabled types.Opt[bool] `json:"personal_wifi_password_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordIsolateGuests types.Opt[bool] `json:"personal_wifi_password_isolate_guests,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordNetworkID types.Opt[string] `json:"personal_wifi_password_network_id,omitzero"` // ^[0-9a-fA-F-]{24,36}$|^$
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordWLANID types.Opt[string] `json:"personal_wifi_password_wlan_id,omitzero"` // ^[0-9a-fA-F-]{24,36}$|^$
	// Only on UniFi Network 11.1.61 and later.
	PersonalWifiPasswordWebhookEnabled types.Opt[bool]   `json:"personal_wifi_password_webhook_enabled,omitzero"`
	PortalCustomized                   types.Opt[bool]   `json:"portal_customized,omitzero"`
	PortalCustomizedAuthenticationText types.Opt[string] `json:"portal_customized_authentication_text,omitzero"`
	PortalCustomizedBgColor            types.Opt[string] `json:"portal_customized_bg_color,omitzero"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedBgImageEnabled     types.Opt[bool]   `json:"portal_customized_bg_image_enabled,omitzero"`
	PortalCustomizedBgImageFilename    types.Opt[string] `json:"portal_customized_bg_image_filename,omitzero"`
	PortalCustomizedBgImageTile        types.Opt[bool]   `json:"portal_customized_bg_image_tile,omitzero"`
	PortalCustomizedBgType             types.Opt[string] `json:"portal_customized_bg_type,omitzero"`        // color|image|gallery
	PortalCustomizedBoxColor           types.Opt[string] `json:"portal_customized_box_color,omitzero"`      // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedBoxLinkColor       types.Opt[string] `json:"portal_customized_box_link_color,omitzero"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedBoxOpacity         types.Opt[int64]  `json:"portal_customized_box_opacity,omitzero"`    // ^[1-9][0-9]?$|^100$|^$
	PortalCustomizedBoxRADIUS          types.Opt[int64]  `json:"portal_customized_box_radius,omitzero"`     // [0-9]|[1-4][0-9]|50
	PortalCustomizedBoxTextColor       types.Opt[string] `json:"portal_customized_box_text_color,omitzero"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedButtonColor        types.Opt[string] `json:"portal_customized_button_color,omitzero"`   // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedButtonText         types.Opt[string] `json:"portal_customized_button_text,omitzero"`
	PortalCustomizedButtonTextColor    types.Opt[string] `json:"portal_customized_button_text_color,omitzero"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	// Only on UniFi Network 11.1.61 and later.
	PortalCustomizedCollectEmailEnabled types.Opt[bool]        `json:"portal_customized_collect_email_enabled,omitzero"`
	PortalCustomizedLanguages           types.OptSlice[string] `json:"portal_customized_languages,omitzero"`  // ^[a-z]{2}([_-][a-zA-Z]{2,4})*$
	PortalCustomizedLinkColor           types.Opt[string]      `json:"portal_customized_link_color,omitzero"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedLogoEnabled         types.Opt[bool]        `json:"portal_customized_logo_enabled,omitzero"`
	PortalCustomizedLogoFilename        types.Opt[string]      `json:"portal_customized_logo_filename,omitzero"`
	PortalCustomizedLogoPosition        types.Opt[string]      `json:"portal_customized_logo_position,omitzero"` // left|center|right
	PortalCustomizedLogoSize            types.Opt[int64]       `json:"portal_customized_logo_size,omitzero"`     // 6[4-9]|[7-9][0-9]|1[0-8][0-9]|19[0-2]
	// Only on UniFi Network 11.1.61 and later.
	PortalCustomizedMarketingOptInEnabled types.Opt[bool] `json:"portal_customized_marketing_opt_in_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	PortalCustomizedPoweredByEnabled       types.Opt[bool]        `json:"portal_customized_powered_by_enabled,omitzero"`
	PortalCustomizedSuccessText            types.Opt[string]      `json:"portal_customized_success_text,omitzero"`
	PortalCustomizedTextColor              types.Opt[string]      `json:"portal_customized_text_color,omitzero"` // ^#[a-zA-Z0-9]{6}$|^#[a-zA-Z0-9]{3}$|^$
	PortalCustomizedTitle                  types.Opt[string]      `json:"portal_customized_title,omitzero"`
	PortalCustomizedTos                    types.Opt[string]      `json:"portal_customized_tos,omitzero"`
	PortalCustomizedTosEnabled             types.Opt[bool]        `json:"portal_customized_tos_enabled,omitzero"`
	PortalCustomizedUnsplashAuthorName     types.Opt[string]      `json:"portal_customized_unsplash_author_name,omitzero"`
	PortalCustomizedUnsplashAuthorUsername types.Opt[string]      `json:"portal_customized_unsplash_author_username,omitzero"`
	PortalCustomizedWelcomeText            types.Opt[string]      `json:"portal_customized_welcome_text,omitzero"`
	PortalCustomizedWelcomeTextEnabled     types.Opt[bool]        `json:"portal_customized_welcome_text_enabled,omitzero"`
	PortalCustomizedWelcomeTextPosition    types.Opt[string]      `json:"portal_customized_welcome_text_position,omitzero"` // under_logo|above_boxes
	PortalEnabled                          types.Opt[bool]        `json:"portal_enabled,omitzero"`
	PortalHostname                         types.Opt[string]      `json:"portal_hostname,omitzero"` // ^[a-zA-Z0-9.-]+$|^$
	PortalUseHostname                      types.Opt[bool]        `json:"portal_use_hostname,omitzero"`
	QuickpayAgreementid                    types.Opt[string]      `json:"x_quickpay_agreementid,omitzero"`
	QuickpayApikey                         types.Opt[string]      `json:"x_quickpay_apikey,omitzero"`
	QuickpayMerchantid                     types.Opt[string]      `json:"x_quickpay_merchantid,omitzero"`
	QuickpayTestmode                       types.Opt[bool]        `json:"quickpay_testmode,omitzero"`
	RADIUSAuthType                         types.Opt[string]      `json:"radius_auth_type,omitzero"` // chap|mschapv2
	RADIUSDisconnectEnabled                types.Opt[bool]        `json:"radius_disconnect_enabled,omitzero"`
	RADIUSDisconnectPort                   types.Opt[int64]       `json:"radius_disconnect_port,omitzero"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	RADIUSEnabled                          types.Opt[bool]        `json:"radius_enabled,omitzero"`
	RADIUSProfileID                        types.Opt[string]      `json:"radiusprofile_id,omitzero"`
	RedirectEnabled                        types.Opt[bool]        `json:"redirect_enabled,omitzero"`
	RedirectHttps                          types.Opt[bool]        `json:"redirect_https,omitzero"`
	RedirectToHttps                        types.Opt[bool]        `json:"redirect_to_https,omitzero"`
	RedirectUrl                            types.Opt[string]      `json:"redirect_url,omitzero"`
	RestrictedDNSEnabled                   types.Opt[bool]        `json:"restricted_dns_enabled,omitzero"`
	RestrictedDNSServers                   types.OptSlice[string] `json:"restricted_dns_servers,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	RestrictedSubnet                       types.Opt[string]      `json:"restricted_subnet_,omitzero"`
	StripeApiKey                           types.Opt[string]      `json:"x_stripe_api_key,omitzero"`
	VoucherCustomized                      types.Opt[bool]        `json:"voucher_customized,omitzero"`
	VoucherEnabled                         types.Opt[bool]        `json:"voucher_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	WalledGardenLinkEnabled types.Opt[bool] `json:"walled_garden_link_enabled,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	WalledGardenLinkText types.Opt[string] `json:"walled_garden_link_text,omitzero"` // ^[^\x00-\x1F\x7F]{0,100}$
	// Only on UniFi Network 11.1.61 and later.
	WalledGardenLinkUrl types.Opt[string] `json:"walled_garden_link_url,omitzero"` // ^[^\x00-\x1F\x7F]{0,2048}$
	WechatAppID         types.Opt[string] `json:"wechat_app_id,omitzero"`
	WechatAppSecret     types.Opt[string] `json:"x_wechat_app_secret,omitzero"`
	WechatEnabled       types.Opt[bool]   `json:"wechat_enabled,omitzero"`
	WechatSecretKey     types.Opt[string] `json:"x_wechat_secret_key,omitzero"`
	WechatShopID        types.Opt[string] `json:"wechat_shop_id,omitzero"`
}

// SettingKey implements Patch.
func (*GuestAccessPatch) SettingKey() string { return "guest_access" }
