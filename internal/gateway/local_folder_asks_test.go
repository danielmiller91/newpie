package gateway

import (
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/yetone/magpie/internal/access"
	"github.com/yetone/magpie/internal/provider"
)

// A group's classifier is told the user's message: one whose provider works
// in a folder on this computer is asked for the agents connected directly
// here, and for no other. A turn from elsewhere goes on unjudged, and the
// classifier doesn't rest for it.
func TestLocalFolderClassifier(t *testing.T) {
	for _, decide := range []bool{false, true} {
		for _, group := range []bool{false, true} {
			if group && !decide {
				continue // a classifier that is a group is one of decision models
			}
			name := map[bool]string{false: "a chat model", true: "a decision model"}[decide]
			if group {
				name = "a decision group"
			}
			t.Run(name, func(t *testing.T) {
				resetClassified(t)
				ownAndWSL(t)
				var cli, small, big atomic.Int32
				up, cls := countedReply(&cli, "1"), "fake-1"
				if decide {
					t.Setenv("FAKE_DECIDE", "1")
					vendor := &decideUp{}
					up = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { cli.Add(1); vendor.ServeHTTP(w, r) })
					cls = "fake-clef"
				}
				pid := localFolderFake(t, "fakeco", true, up)
				serveOn(t, "a", "sk-a", []string{"small"}, countedReply(&small, "from small"))
				serveOn(t, "b", "sk-b", []string{"big"}, countedReply(&big, "from big"))
				classifier := pid + "/" + cls
				if group {
					if err := provider.SaveGroup(provider.Group{ID: "d", Name: "D", Members: []string{classifier}}); err != nil {
						t.Fatal(err)
					}
					classifier = "group/d"
				}
				if err := provider.SaveGroup(provider.Group{ID: "r", Name: "R", Members: []string{"a/small", "b/big"}, Routing: provider.Ordered,
					Classifier: classifier, Rules: []provider.Rule{{Use: "b/big", Intent: "bug"}}}); err != nil {
					t.Fatal(err)
				}
				s := New()
				for i, c := range callersFrom {
					cli.Store(0)
					small.Store(0)
					big.Store(0)
					body := `{"model":"group/r","messages":[{"role":"user","content":"fix the bug number ` + string(rune('a'+i)) + `"}]}`
					rec := askFrom(s, "/v1/chat/completions", body, c.from, c.key, c.value)
					r := lastRoute(s)
					if rec.Code != 200 {
						t.Fatalf("%s: %d %s", c.name, rec.Code, rec.Body)
					}
					if c.direct {
						if cli.Load() == 0 || big.Load() != 1 || r.Rule == nil || r.Rule.N != 1 {
							t.Errorf("%s: asked the classifier %d times, small %d, big %d: %+v", c.name, cli.Load(), small.Load(), big.Load(), r.Rule)
						}
						continue
					}
					if cli.Load() != 0 || small.Load() != 1 {
						t.Errorf("%s: asked the classifier %d times, small %d, big %d", c.name, cli.Load(), small.Load(), big.Load())
					}
					if r.Rule == nil || r.Rule.Classified == nil || !strings.Contains(r.Rule.Classified.Error, "works in a folder on the computer magpie runs on") {
						t.Errorf("%s: the turn's record doesn't say why: %+v", c.name, r.Rule)
					}
					classified.Lock()
					rests := len(classified.failed)
					classified.Unlock()
					if rests != 0 || len(restsOfProvider(pid)) != 0 {
						t.Errorf("%s: the classifier rests: %d, %v", c.name, rests, restsOfProvider(pid))
					}
				}
				// and an agent here is judged right after
				cli.Store(0)
				big.Store(0)
				if rec := askFrom(s, "/v1/chat/completions", `{"model":"group/r","messages":[{"role":"user","content":"fix one more bug"}]}`, "127.0.0.1:1", "User-Agent", "pi/0.9"); rec.Code != 200 || cli.Load() == 0 || big.Load() != 1 {
					t.Errorf("here, after: %d, asked the classifier %d times, big %d: %s", rec.Code, cli.Load(), big.Load(), rec.Body)
				}
			})
		}
	}
}

// An agent here that asks what one elsewhere is asking already doesn't take
// the refusal, which is that one's: it asks the classifier itself.
func TestClassificationRefusedToOneIsAskedForAnother(t *testing.T) {
	resetClassified(t)
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		want := verdict{Intent: "bug"}
		ask := func(who access.Identity, _ string, _ []string, _ before, _ bool, _ string) (verdict, error) {
			if who.Elsewhere() {
				<-release
				return verdict{}, notForAsker{errors.New("not for you")}
			}
			return want, nil
		}
		run := func(who access.Identity) chan classifyResult {
			out := make(chan classifyResult, 1)
			go func() {
				v, cached, err := classify(ask, who, t.Name(), []string{"bug"}, before{}, false, "fix this")
				out <- classifyResult{v, cached, err}
			}()
			synctest.Wait()
			return out
		}
		away := run(access.Identity{}.FromElsewhere())
		here := run(access.Identity{})
		close(release)
		if got := <-away; !errors.As(got.err, new(notForAsker)) {
			t.Errorf("elsewhere: %+v", got)
		}
		if got := <-here; got.err != nil || got.v != want {
			t.Errorf("here: %+v, want %+v", got, want)
		}
	})
}
