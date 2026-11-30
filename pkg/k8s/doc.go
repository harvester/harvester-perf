// Package k8s holds the cluster helpers that suites share. Use them instead of
// writing client-go code in a suite. Every helper takes a [suites.Clients] and
// a context; cancelling the context aborts API calls and waits.
package k8s
