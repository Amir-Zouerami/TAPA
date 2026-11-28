package realtime

import (
	"context"
	"fmt"

	"github.com/eclipse/paho.golang/paho"
)

// subscriptionSet remembers the topic filters of a session in subscription order so they can be
// replayed after a reconnect. It is not synchronised; the owning session's mutex guards it.
type subscriptionSet struct {
	order []string
	opts  map[string]paho.SubscribeOptions
}

// add records (or replaces) a filter.
func (s *subscriptionSet) add(opt paho.SubscribeOptions) {
	if s.opts == nil {
		s.opts = make(map[string]paho.SubscribeOptions)
	}

	if _, exists := s.opts[opt.Topic]; !exists {
		s.order = append(s.order, opt.Topic)
	}

	s.opts[opt.Topic] = opt
}

func (s *subscriptionSet) remove(topic string) {
	if _, exists := s.opts[topic]; !exists {
		return
	}

	delete(s.opts, topic)
	for i, t := range s.order {
		if t == topic {
			s.order = append(s.order[:i], s.order[i+1:]...)
			break
		}
	}
}

// list returns the filters in subscription order.
func (s *subscriptionSet) list() []paho.SubscribeOptions {
	out := make([]paho.SubscribeOptions, 0, len(s.order))
	for _, topic := range s.order {
		out = append(out, s.opts[topic])
	}

	return out
}

// mqttSubscriber is the part of autopaho's ConnectionManager that resubscription needs.
type mqttSubscriber interface {
	Subscribe(ctx context.Context, s *paho.Subscribe) (*paho.Suback, error)
}

// resubscribeAll sends every tracked filter in one SUBSCRIBE and verifies the broker accepted each.
func resubscribeAll(ctx context.Context, sub mqttSubscriber, subs []paho.SubscribeOptions) error {
	suback, err := sub.Subscribe(ctx, &paho.Subscribe{Subscriptions: subs})
	if err != nil {
		return err
	}

	return checkSuback(suback, len(subs))
}

// mqttFailureLimit is the first reason code of the MQTT 5 failure range.
const mqttFailureLimit = 0x80

// checkSuback turns a SUBACK carrying failure reason codes into an error.
func checkSuback(suback *paho.Suback, want int) error {
	if suback == nil || len(suback.Reasons) < want {
		return fmt.Errorf("mqtt subscribe: incomplete SUBACK from broker")
	}

	for _, code := range suback.Reasons {
		if code >= mqttFailureLimit {
			return fmt.Errorf("mqtt subscribe rejected by broker: %s (0x%02X)%s", reasonText(code), code, reasonString(suback))
		}
	}

	return nil
}

func reasonString(suback *paho.Suback) string {
	if suback.Properties == nil || suback.Properties.ReasonString == "" {
		return ""
	}

	return ": " + suback.Properties.ReasonString
}

// checkPublishResponse turns a PUBACK/PUBREC carrying a failure reason code into an error. QoS 0
// publishes have no response.
func checkPublishResponse(resp *paho.PublishResponse) error {
	if resp == nil || resp.ReasonCode < mqttFailureLimit {
		return nil
	}

	msg := fmt.Sprintf("mqtt publish rejected by broker: %s (0x%02X)", reasonText(resp.ReasonCode), resp.ReasonCode)
	if resp.Properties != nil && resp.Properties.ReasonString != "" {
		msg += ": " + resp.Properties.ReasonString
	}

	return fmt.Errorf("%s", msg)
}

// reasonText names the MQTT 5 failure codes users meet most often.
func reasonText(code byte) string {
	switch code {
	case 0x80:
		return "unspecified error"
	case 0x83:
		return "implementation specific error"
	case 0x87:
		return "not authorized"
	case 0x8F:
		return "topic filter invalid"
	case 0x90:
		return "topic name invalid"
	case 0x91:
		return "packet identifier in use"
	case 0x97:
		return "quota exceeded"
	case 0x9E:
		return "shared subscriptions not supported"
	case 0xA1:
		return "subscription identifiers not supported"
	case 0xA2:
		return "wildcard subscriptions not supported"
	}

	return "failure"
}
