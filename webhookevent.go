// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package dodopayments

import (
	"github.com/dodopayments/dodopayments-go/option"
)

// WebhookEventService contains methods and other services that help with
// interacting with the Dodo Payments API.
//
// Note, unlike clients, this service does not read variables from the environment
// automatically. You should not instantiate this service directly, and instead use
// the [NewWebhookEventService] method instead.
type WebhookEventService struct {
	Options []option.RequestOption
}

// NewWebhookEventService generates a new service that applies the given options to
// each request. These options are applied after the parent client's options (if
// there is one), and before any request-specific options.
func NewWebhookEventService(opts ...option.RequestOption) (r *WebhookEventService) {
	r = &WebhookEventService{}
	r.Options = opts
	return
}

// Event types for Dodo events
type WebhookEventType string

const (
	WebhookEventTypePaymentSucceeded                  WebhookEventType = "payment.succeeded"
	WebhookEventTypePaymentFailed                     WebhookEventType = "payment.failed"
	WebhookEventTypePaymentProcessing                 WebhookEventType = "payment.processing"
	WebhookEventTypePaymentCancelled                  WebhookEventType = "payment.cancelled"
	WebhookEventTypeRefundSucceeded                   WebhookEventType = "refund.succeeded"
	WebhookEventTypeRefundFailed                      WebhookEventType = "refund.failed"
	WebhookEventTypeDisputeOpened                     WebhookEventType = "dispute.opened"
	WebhookEventTypeDisputeExpired                    WebhookEventType = "dispute.expired"
	WebhookEventTypeDisputeAccepted                   WebhookEventType = "dispute.accepted"
	WebhookEventTypeDisputeCancelled                  WebhookEventType = "dispute.cancelled"
	WebhookEventTypeDisputeChallenged                 WebhookEventType = "dispute.challenged"
	WebhookEventTypeDisputeWon                        WebhookEventType = "dispute.won"
	WebhookEventTypeDisputeLost                       WebhookEventType = "dispute.lost"
	WebhookEventTypeSubscriptionActive                WebhookEventType = "subscription.active"
	WebhookEventTypeSubscriptionRenewed               WebhookEventType = "subscription.renewed"
	WebhookEventTypeSubscriptionOnHold                WebhookEventType = "subscription.on_hold"
	WebhookEventTypeSubscriptionPastDue               WebhookEventType = "subscription.past_due"
	WebhookEventTypeSubscriptionPaused                WebhookEventType = "subscription.paused"
	WebhookEventTypeSubscriptionUnpaused              WebhookEventType = "subscription.unpaused"
	WebhookEventTypeSubscriptionCancelled             WebhookEventType = "subscription.cancelled"
	WebhookEventTypeSubscriptionFailed                WebhookEventType = "subscription.failed"
	WebhookEventTypeSubscriptionExpired               WebhookEventType = "subscription.expired"
	WebhookEventTypeSubscriptionPlanChanged           WebhookEventType = "subscription.plan_changed"
	WebhookEventTypeSubscriptionUpdated               WebhookEventType = "subscription.updated"
	WebhookEventTypeSubscriptionUpdatePaymentMethod   WebhookEventType = "subscription.update_payment_method"
	WebhookEventTypeSubscriptionPaymentMethodInactive WebhookEventType = "subscription.payment_method_inactive"
	WebhookEventTypeSubscriptionUpcomingResume        WebhookEventType = "subscription.upcoming_resume"
	WebhookEventTypeInvoiceFinalized                  WebhookEventType = "invoice.finalized"
	WebhookEventTypeInvoiceSent                       WebhookEventType = "invoice.sent"
	WebhookEventTypeInvoicePaid                       WebhookEventType = "invoice.paid"
	WebhookEventTypeInvoicePaymentFailed              WebhookEventType = "invoice.payment_failed"
	WebhookEventTypeInvoicePastDue                    WebhookEventType = "invoice.past_due"
	WebhookEventTypeInvoiceReopened                   WebhookEventType = "invoice.reopened"
	WebhookEventTypeInvoiceVoided                     WebhookEventType = "invoice.voided"
	WebhookEventTypeInvoiceMarkedUncollectable        WebhookEventType = "invoice.marked_uncollectable"
	WebhookEventTypeLicenseKeyCreated                 WebhookEventType = "license_key.created"
	WebhookEventTypePayoutCreated                     WebhookEventType = "payout.created"
	WebhookEventTypePayoutOnHold                      WebhookEventType = "payout.on_hold"
	WebhookEventTypePayoutInProgress                  WebhookEventType = "payout.in_progress"
	WebhookEventTypePayoutFailed                      WebhookEventType = "payout.failed"
	WebhookEventTypePayoutSuccess                     WebhookEventType = "payout.success"
	WebhookEventTypeCreditAdded                       WebhookEventType = "credit.added"
	WebhookEventTypeCreditDeducted                    WebhookEventType = "credit.deducted"
	WebhookEventTypeCreditExpired                     WebhookEventType = "credit.expired"
	WebhookEventTypeCreditRolledOver                  WebhookEventType = "credit.rolled_over"
	WebhookEventTypeCreditRolloverForfeited           WebhookEventType = "credit.rollover_forfeited"
	WebhookEventTypeCreditOverageCharged              WebhookEventType = "credit.overage_charged"
	WebhookEventTypeCreditOverageReset                WebhookEventType = "credit.overage_reset"
	WebhookEventTypeCreditManualAdjustment            WebhookEventType = "credit.manual_adjustment"
	WebhookEventTypeCreditBalanceLow                  WebhookEventType = "credit.balance_low"
	WebhookEventTypeCreditAutoTopUpSucceeded          WebhookEventType = "credit.auto_top_up.succeeded"
	WebhookEventTypeCreditAutoTopUpFailed             WebhookEventType = "credit.auto_top_up.failed"
	WebhookEventTypeAbandonedCheckoutDetected         WebhookEventType = "abandoned_checkout.detected"
	WebhookEventTypeAbandonedCheckoutRecovered        WebhookEventType = "abandoned_checkout.recovered"
	WebhookEventTypeCheckoutSessionBlocked            WebhookEventType = "checkout_session.blocked"
	WebhookEventTypeCheckoutSessionCreated            WebhookEventType = "checkout_session.created"
	WebhookEventTypeCheckoutSessionUpdated            WebhookEventType = "checkout_session.updated"
	WebhookEventTypeCheckoutSessionExpired            WebhookEventType = "checkout_session.expired"
	WebhookEventTypeCustomerCreated                   WebhookEventType = "customer.created"
	WebhookEventTypeCustomerUpdated                   WebhookEventType = "customer.updated"
	WebhookEventTypeProductCreated                    WebhookEventType = "product.created"
	WebhookEventTypeProductUpdated                    WebhookEventType = "product.updated"
	WebhookEventTypeDiscountCreated                   WebhookEventType = "discount.created"
	WebhookEventTypeDiscountUpdated                   WebhookEventType = "discount.updated"
	WebhookEventTypeDiscountDeleted                   WebhookEventType = "discount.deleted"
	WebhookEventTypeSubscriptionReactivated           WebhookEventType = "subscription.reactivated"
	WebhookEventTypeDunningStarted                    WebhookEventType = "dunning.started"
	WebhookEventTypeDunningRecovered                  WebhookEventType = "dunning.recovered"
	WebhookEventTypeEntitlementGrantCreated           WebhookEventType = "entitlement_grant.created"
	WebhookEventTypeEntitlementGrantDelivered         WebhookEventType = "entitlement_grant.delivered"
	WebhookEventTypeEntitlementGrantFailed            WebhookEventType = "entitlement_grant.failed"
	WebhookEventTypeEntitlementGrantRevoked           WebhookEventType = "entitlement_grant.revoked"
)

func (r WebhookEventType) IsKnown() bool {
	switch r {
	case WebhookEventTypePaymentSucceeded, WebhookEventTypePaymentFailed, WebhookEventTypePaymentProcessing, WebhookEventTypePaymentCancelled, WebhookEventTypeRefundSucceeded, WebhookEventTypeRefundFailed, WebhookEventTypeDisputeOpened, WebhookEventTypeDisputeExpired, WebhookEventTypeDisputeAccepted, WebhookEventTypeDisputeCancelled, WebhookEventTypeDisputeChallenged, WebhookEventTypeDisputeWon, WebhookEventTypeDisputeLost, WebhookEventTypeSubscriptionActive, WebhookEventTypeSubscriptionRenewed, WebhookEventTypeSubscriptionOnHold, WebhookEventTypeSubscriptionPastDue, WebhookEventTypeSubscriptionPaused, WebhookEventTypeSubscriptionUnpaused, WebhookEventTypeSubscriptionCancelled, WebhookEventTypeSubscriptionFailed, WebhookEventTypeSubscriptionExpired, WebhookEventTypeSubscriptionPlanChanged, WebhookEventTypeSubscriptionUpdated, WebhookEventTypeSubscriptionUpdatePaymentMethod, WebhookEventTypeSubscriptionPaymentMethodInactive, WebhookEventTypeSubscriptionUpcomingResume, WebhookEventTypeInvoiceFinalized, WebhookEventTypeInvoiceSent, WebhookEventTypeInvoicePaid, WebhookEventTypeInvoicePaymentFailed, WebhookEventTypeInvoicePastDue, WebhookEventTypeInvoiceReopened, WebhookEventTypeInvoiceVoided, WebhookEventTypeInvoiceMarkedUncollectable, WebhookEventTypeLicenseKeyCreated, WebhookEventTypePayoutCreated, WebhookEventTypePayoutOnHold, WebhookEventTypePayoutInProgress, WebhookEventTypePayoutFailed, WebhookEventTypePayoutSuccess, WebhookEventTypeCreditAdded, WebhookEventTypeCreditDeducted, WebhookEventTypeCreditExpired, WebhookEventTypeCreditRolledOver, WebhookEventTypeCreditRolloverForfeited, WebhookEventTypeCreditOverageCharged, WebhookEventTypeCreditOverageReset, WebhookEventTypeCreditManualAdjustment, WebhookEventTypeCreditBalanceLow, WebhookEventTypeCreditAutoTopUpSucceeded, WebhookEventTypeCreditAutoTopUpFailed, WebhookEventTypeAbandonedCheckoutDetected, WebhookEventTypeAbandonedCheckoutRecovered, WebhookEventTypeCheckoutSessionBlocked, WebhookEventTypeCheckoutSessionCreated, WebhookEventTypeCheckoutSessionUpdated, WebhookEventTypeCheckoutSessionExpired, WebhookEventTypeCustomerCreated, WebhookEventTypeCustomerUpdated, WebhookEventTypeProductCreated, WebhookEventTypeProductUpdated, WebhookEventTypeDiscountCreated, WebhookEventTypeDiscountUpdated, WebhookEventTypeDiscountDeleted, WebhookEventTypeSubscriptionReactivated, WebhookEventTypeDunningStarted, WebhookEventTypeDunningRecovered, WebhookEventTypeEntitlementGrantCreated, WebhookEventTypeEntitlementGrantDelivered, WebhookEventTypeEntitlementGrantFailed, WebhookEventTypeEntitlementGrantRevoked:
		return true
	}
	return false
}
