// Package waltrack is the official Go SDK for the Waltrack API (https://www.waltrack.dev).
//
// Track Walmart prices and products with a scheduled watchlist, price history and alerts.
//
// Create one client and reuse it:
//
//	client, err := waltrack.NewClient("", nil) // reads WALTRACK_API_KEY
//	response, err := client.SearchWalmart(ctx, ...)
//
// Every documented endpoint has a typed method; Client.Request reaches any other path.
package waltrack
