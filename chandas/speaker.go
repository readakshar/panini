// Narrator / speaker attribution lines (`अर्जुन उवाच ।`, `सूत उवाच`, `ऋषय ऊचुः ।`) that editions
// print before a verse. They are not part of the verse and must not be scanned for meter.

package chandas

import "strings"

func isDandaAt(s string, i int) bool {
	return i+2 < len(s) && s[i] == 0xE0 && s[i+1] == 0xA5 && (s[i+2] == 0xA4 || s[i+2] == 0xA5)
}

func isSpeakerVerb(seg string) bool {
	// उवाच / प्रोवाच / श्रीभगवानुवाच (all end in वाच), ऊचुः / ऊचतुः (with independent or matra ū).
	return strings.HasSuffix(seg, "वाच") || strings.HasSuffix(seg, "ऊचुः") || strings.HasSuffix(seg, "ूचुः") || strings.HasSuffix(seg, "ऊचतुः") || strings.HasSuffix(seg, "ूचतुः")
}

// StripSpeakerLabel returns `text` with a leading speaker label removed. Only a short first segment (<= 4 words,
// <= 72 bytes, ending at the first danda or newline) whose last word is a speech verb qualifies,
// so a hemistich that merely ends in उवाच is never dropped.
func StripSpeakerLabel(text string) string {
	a := 0
	for a < len(text) && (text[a] == ' ' || text[a] == '\n' || text[a] == '\r' || text[a] == '\t') {
		a++
	}
	end := -1
	next := -1
	for i := a; i < len(text); i++ {
		if text[i] == '\n' {
			end = i
			next = i + 1
			break
		}
		if isDandaAt(text, i) {
			end = i
			next = i + 3
			break
		}
		// Past the length of a label there is none, whatever follows.
		if i-a >= 72 && text[i] != ' ' && text[i] != ':' && text[i] != '\r' && text[i] != '\t' {
			return text
		}
	}
	if end < 0 {
		return text
	}
	b := end
	for b > a && (text[b-1] == ' ' || text[b-1] == ':' || text[b-1] == '\r' || text[b-1] == '\t') {
		b--
	}
	if b <= a || b-a > 72 {
		return text
	}
	seg := text[a:b]
	if strings.Count(seg, " ") > 3 || !isSpeakerVerb(seg) {
		return text
	}
	// A second danda right after the label (`उवाच ॥`) belongs to the label too.
	n := next
	for n < len(text) && text[n] == ' ' {
		n++
	}
	if isDandaAt(text, n) {
		n += 3
	}
	return text[n:]
}
