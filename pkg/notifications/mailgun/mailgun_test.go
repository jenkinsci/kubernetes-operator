package mailgun

import (
	"fmt"
	"strings"
	"testing"

	"github.com/jenkinsci/kubernetes-operator/api/v1alpha2"
	"github.com/jenkinsci/kubernetes-operator/pkg/notifications/event"
	"github.com/jenkinsci/kubernetes-operator/pkg/notifications/provider"
	"github.com/jenkinsci/kubernetes-operator/pkg/notifications/reason"

	"github.com/stretchr/testify/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestGenerateMessages(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		crName := "test-jenkins"
		crNamespace := "test-namespace"
		phase := event.PhaseBase
		level := v1alpha2.NotificationLevelInfo
		res := reason.NewUndefined(reason.KubernetesSource, []string{"test-string"}, "test-verbose")

		s := MailGun{
			k8sClient: fake.NewClientBuilder().Build(),
			config: v1alpha2.Notification{
				Verbose: true,
			},
		}

		e := event.Event{
			Jenkins: v1alpha2.Jenkins{
				ObjectMeta: metav1.ObjectMeta{
					Name:      crName,
					Namespace: crNamespace,
				},
			},
			Phase:  phase,
			Level:  level,
			Reason: res,
		}

		var statusMessage strings.Builder
		r := strings.Join(e.Reason.Verbose(), "</li><li>")

		statusMessage.WriteString("<ul><li>")
		statusMessage.WriteString(r)
		statusMessage.WriteString("</li></ul>")

		want := s.generateMessage(e)

		got := fmt.Sprintf(content, s.getStatusColor(e.Level),
			provider.NotificationTitle(e), statusMessage.String(), e.Jenkins.Name, e.Phase)

		assert.Equal(t, want, got)
	})

	t.Run("with nils", func(t *testing.T) {
		crName := "nil"
		crNamespace := "nil"
		phase := event.PhaseBase
		level := v1alpha2.NotificationLevelInfo
		res := reason.NewUndefined(reason.KubernetesSource, []string{"nil"}, "nil")

		s := MailGun{
			k8sClient: fake.NewClientBuilder().Build(),
			config: v1alpha2.Notification{
				Verbose: true,
			},
		}

		e := event.Event{
			Jenkins: v1alpha2.Jenkins{
				ObjectMeta: metav1.ObjectMeta{
					Name:      crName,
					Namespace: crNamespace,
				},
			},
			Phase:  phase,
			Level:  level,
			Reason: res,
		}

		var statusMessage strings.Builder
		r := strings.Join(e.Reason.Verbose(), "</li><li>")

		statusMessage.WriteString("<ul><li>")
		statusMessage.WriteString(r)
		statusMessage.WriteString("</li></ul>")

		want := s.generateMessage(e)

		got := fmt.Sprintf(content, s.getStatusColor(e.Level),
			provider.NotificationTitle(e), statusMessage.String(), e.Jenkins.Name, e.Phase)

		assert.Equal(t, want, got)
	})

	t.Run("with empty strings", func(t *testing.T) {
		crName := ""
		crNamespace := ""
		phase := event.PhaseBase
		level := v1alpha2.NotificationLevelInfo
		res := reason.NewUndefined(reason.KubernetesSource, []string{""}, "")

		s := MailGun{
			k8sClient: fake.NewClientBuilder().Build(),
			config: v1alpha2.Notification{
				Verbose: true,
			},
		}

		e := event.Event{
			Jenkins: v1alpha2.Jenkins{
				ObjectMeta: metav1.ObjectMeta{
					Name:      crName,
					Namespace: crNamespace,
				},
			},
			Phase:  phase,
			Level:  level,
			Reason: res,
		}

		var statusMessage strings.Builder
		r := strings.Join(e.Reason.Verbose(), "</li><li>")

		statusMessage.WriteString("<ul><li>")
		statusMessage.WriteString(r)
		statusMessage.WriteString("</li></ul>")

		want := s.generateMessage(e)

		got := fmt.Sprintf(content, s.getStatusColor(e.Level),
			provider.NotificationTitle(e), statusMessage.String(), e.Jenkins.Name, e.Phase)

		assert.Equal(t, want, got)
	})

	t.Run("with utf-8 characters", func(t *testing.T) {
		crName := "ąśćńółżź"
		crNamespace := "ąśćńółżź"
		phase := event.PhaseBase
		level := v1alpha2.NotificationLevelInfo
		res := reason.NewUndefined(reason.KubernetesSource, []string{"ąśćńółżź"}, "ąśćńółżź")

		s := MailGun{
			k8sClient: fake.NewClientBuilder().Build(),
			config: v1alpha2.Notification{
				Verbose: true,
			},
		}

		e := event.Event{
			Jenkins: v1alpha2.Jenkins{
				ObjectMeta: metav1.ObjectMeta{
					Name:      crName,
					Namespace: crNamespace,
				},
			},
			Phase:  phase,
			Level:  level,
			Reason: res,
		}

		var statusMessage strings.Builder
		r := strings.Join(e.Reason.Verbose(), "</li><li>")

		statusMessage.WriteString("<ul><li>")
		statusMessage.WriteString(r)
		statusMessage.WriteString("</li></ul>")

		want := s.generateMessage(e)

		got := fmt.Sprintf(content, s.getStatusColor(e.Level),
			provider.NotificationTitle(e), statusMessage.String(), e.Jenkins.Name, e.Phase)

		assert.Equal(t, want, got)
	})
}

func TestGenerateMessageReasons(t *testing.T) {
	for _, tt := range []struct {
		name    string
		verbose bool
		reasons []string
		want    string
	}{
		{
			name:    "keeps the end of the last reason",
			reasons: []string{"EOF on channel nil"},
			want:    "<ul><li>EOF on channel nil</li></ul>",
		},
		{
			name:    "escapes HTML",
			reasons: []string{"at Script1.<init>(Script1.groovy:3)"},
			want:    "<ul><li>at Script1.&lt;init&gt;(Script1.groovy:3)</li></ul>",
		},
		{
			name:    "several verbose reasons",
			verbose: true,
			reasons: []string{"first", "/var/lib/kubelet/cgi"},
			want:    "<ul><li>first</li><li>/var/lib/kubelet/cgi</li></ul>",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res := reason.NewUndefined(reason.KubernetesSource, tt.reasons)
			m := MailGun{config: v1alpha2.Notification{Verbose: tt.verbose}}

			assert.Contains(t, m.generateMessage(event.Event{Reason: res}), "<h3>"+tt.want+"</h3>")
		})
	}
}
