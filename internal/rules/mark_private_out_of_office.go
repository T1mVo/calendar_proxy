package rules

import ics "github.com/arran4/golang-ical"

// busyStatusProperty is Outlook's extended property for free/busy
// display; "OOF" renders as "Out of Office".
//
// Built as a plain ComponentProperty rather than via
// ics.ComponentPropertyExtended: that helper has swapped
// strings.TrimPrefix arguments in golang-ical v0.3.8 and always returns
// "X-X-" regardless of input.
const busyStatusProperty = ics.ComponentProperty("X-MICROSOFT-CDO-BUSYSTATUS")

// MarkPrivateOutOfOffice marks every appointment as private
// (CLASS:PRIVATE) and sets the Outlook-specific busy status to "out of
// office" (X-MICROSOFT-CDO-BUSYSTATUS:OOF), so appointment details stay
// hidden from coworkers while the time still shows as blocked.
type MarkPrivateOutOfOffice struct{}

func (MarkPrivateOutOfOffice) Apply(cal *ics.Calendar) error {
	for _, event := range cal.Events() {
		event.SetClass(ics.ClassificationPrivate)
		event.SetProperty(busyStatusProperty, "OOF")
	}
	return nil
}
