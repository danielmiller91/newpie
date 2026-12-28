package gateway

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/yetone/magpie/internal/provider"
)

const artifactCallAudioChunk = 1 << 20

type geminiLiveCtx struct{}

func geminiLive(ctx context.Context) bool {
	on, _ := ctx.Value(geminiLiveCtx{}).(bool)
	return on
}

func geminiLiveURL(p provider.Provider) (string, string) {
	if p.Account != nil {
		return "", p.Name + " is signed in with an account, and Gemini Live takes an API key"
	}
	if p.IsRemoteMagpie() {
		return "", p.Name + " is another magpie, which has no Gemini Live"
	}
	u, err := url.Parse(strings.TrimSpace(p.Gemini))
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", p.Name + " has no Gemini API, so no Gemini Live"
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: "/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent"}).String(), ""
}

func liveAudio(b []byte) bool {
	var f struct {
		Input struct {
			Chunks []struct {
				Mime string `json:"mimeType"`
				Data string `json:"data"`
			} `json:"mediaChunks"`
		} `json:"realtimeInput"`
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&f) != nil || len(f.Input.Chunks) != 1 {
		return false
	}
	c := f.Input.Chunks[0]
	return c.Mime == liveAudioType && callAudioOK(c.Data)
}

const liveAudioType = "audio/pcm;rate=24000"

func callAudioOK(data string) bool {
	if data == "" || len(data) > artifactCallAudioChunk {
		return false
	}
	_, err := base64.StdEncoding.DecodeString(data)
	return err == nil
}

func (rs *realtimeSession) heardLive(b []byte) {
	if e := topGet(b, "error"); e.Exists() {
		rs.mu.Lock()
		rs.lastErr = e.Get("message").String()
		rs.mu.Unlock()
	}
	if u := topGet(b, "usageMetadata"); u.Exists() {
		in, cached := int(u.Get("promptTokenCount").Int())+int(u.Get("toolUsePromptTokenCount").Int()), int(u.Get("cachedContentTokenCount").Int())
		cached = min(cached, in)
		rs.mu.Lock()
		rs.turn = &Usage{Input: in - cached, Output: int(u.Get("responseTokenCount").Int()) + int(u.Get("thoughtsTokenCount").Int()), CacheRead: cached}
		rs.mu.Unlock()
	}
	if topGet(b, "serverContent").Get("turnComplete").Bool() || topGet(b, "toolCall").Exists() {
		rs.liveCounted()
	}
}

func (rs *realtimeSession) liveCounted() {
	rs.mu.Lock()
	u := rs.turn
	rs.turn = nil
	if u != nil {
		rs.total.Input += u.Input
		rs.total.Output += u.Output
		rs.total.CacheRead += u.CacheRead
	}
	rs.mu.Unlock()
	if u != nil && rs.done != nil {
		rs.done(http.StatusOK, *u)
	}
}
