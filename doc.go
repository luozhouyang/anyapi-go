// Package anyapi is the Go SDK for AnyAPI: any API, one wallet, USD, no subscriptions.
//
// Construct a client with NewClient, then call typed methods on its platform namespaces:
//
//	client, err := anyapi.NewClient(anyapi.WithAPIKey(os.Getenv("ANYAPI_API_KEY")))
//	if err != nil {
//		return err
//	}
//	result, err := client.Ahrefs.Backlinks(ctx, anyapi.AhrefsBacklinksInput{URL: "ahrefs.com"})
//	if err != nil {
//		return err
//	}
//	data, err := result.Unwrap()
//
// Use Client.Run for an untyped raw JSON call by slug. All network calls accept a context
// and support per-call RequestOption values for response shaping, timeouts, retries,
// idempotency keys, and in-progress wait budgets.
package anyapi
