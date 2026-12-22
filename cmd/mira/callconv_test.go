package main

import "testing"

// MS-59: a voice turn's session key leads to its conversation, where the
// urgent call's message is looked up; another channel's never does.
func TestMS59_AVoiceTurnLeadsToItsCallsConversation(t *testing.T) {
	for key, want := range map[string]string{"voice:conv-call1": "conv-call1", "telegram:conv-call1": "", "": ""} {
		if got := callConversation(key); got != want {
			t.Errorf("%q: %q, want %q", key, got, want)
		}
	}
}
