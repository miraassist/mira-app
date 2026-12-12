package conversation

import "testing"

func TestExpectsReply(t *testing.T) {
	yes := []string{
		"Welche Lampe meinst du?",
		"Bitte gib an, was du einstellen möchtest und in welchem Raum.",
		"Das Licht ist an. Soll ich auch die Heizung einschalten.",
		"Sag mir bitte, in welchem Raum.",
		"In welchem Raum soll es sein?",
		"Okay. Welche Temperatur hättest du gern.",
		"Bitte bestätige, dass ich die Haustür abschließen soll.",
		// A filler after the question: the sentence before the last counts.
		"Richtig! Weiter zur zweiten Frage: Wie viele Beine hat eine Spinne? Ich warte auf deine Antwort.",
		"Richtig!\n\n Wofür steht RAM?\n\n Ich warte.",
	}
	no := []string{
		"Das Küchenlicht ist an.",
		"Es sind einundzwanzig Grad.",
		"Ich weiß nicht, wo die Waschmaschine steht.",
		"Erledigt!",
		"",
		"Was für ein schöner Tag. Das Licht ist an.",
		"Wie gewünscht ist das Licht an.",
		"Erledigt. Wie besprochen läuft die Heizung jetzt.",
	}
	for _, s := range yes {
		if !expectsReply(s) {
			t.Errorf("expectsReply(%q) = false", s)
		}
	}
	for _, s := range no {
		if expectsReply(s) {
			t.Errorf("expectsReply(%q) = true", s)
		}
	}
}

func TestKL07_AQuestionMarkOfAnotherScriptKeepsItListening(t *testing.T) {
	yes := []string{
		"Ποιο είναι το αγαπημένο σου φαγητό\u037e",                       // Greek question mark
		"Δεν έχω σημειώσει τι αγοράζετε συνήθως. Ποια πράγματα να βάλω;", // the plain semicolon models write for it
		"Τι σημαίνει RAM; Περιμένω την απάντησή σου.",                    // a filler after the question
		"هل تريد أن أشغل الضوء؟",
		"你想开哪盏灯？",
		"你想开哪盏灯？我等你的回答。",
		"ስምህ ማን ነው፧",
	}
	no := []string{
		"Το φως άναψε.",
		"Δεν κατάλαβα τι είπες.",
		// A request without a question mark: the prompt's rule and keep_listening, not a list of phrases.
		"Δεν κατάλαβα τι είπες — μίλησέ μου ξανά.",
		"灯已经开了。",
		"تم تشغيل الضوء.",
	}
	for _, s := range yes {
		if !expectsReply(s) {
			t.Errorf("expectsReply(%q) = false", s)
		}
	}
	for _, s := range no {
		if expectsReply(s) {
			t.Errorf("expectsReply(%q) = true", s)
		}
	}
}

func TestKL08_APlainSemicolonIsAQuestionMarkOnlyInGreek(t *testing.T) {
	for s, want := range map[string]bool{
		"Θέλεις να ανάψω το φως;":     true,
		"All set; the light is on.":   false,
		"All set;":                    false,
		"Το φως άναψε. All set;":      false, // the Greek clause ended before
		"Das Licht ist an; erledigt;": false,
	} {
		if got := expectsReply(s); got != want {
			t.Errorf("expectsReply(%q) = %v, want %v", s, got, want)
		}
	}
}
