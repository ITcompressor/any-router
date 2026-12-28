// Вкладка «TTS» админки — отладка синтеза речи: проверить голос/манеру/темп на
// TTS-провайдере (soft/tts или другой OpenAI-совместимый /v1/audio/speech),
// не собирая curl руками. Три JSON-эндпоинта под admin-токеном:
//
//	GET  /admin/api/tts/models            — модели TTS из кэша (id с tts в имени)
//	GET  /admin/api/tts/voices?provider=  — голоса апстрима (GET {baseurl}/voices)
//	POST /admin/api/tts/speech            — синтез: тело {model, input, voice, …} →
//	                                        тот же proxy.Chat, что и /v1 (админ — без
//	                                        прав-ограничений, в Langfuse не пишем);
//	                                        ответ — аудио-байты + X-Audio-*
package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ITcompressor/any-router/internal/proxy"
)

// ttsLooksLike — модель похожа на TTS по id (TTS-сервис не отдаёт capabilities).
func ttsLooksLike(id string) bool {
	return strings.Contains(strings.ToLower(id), "tts")
}

// adminTTSModels — TTS-модели из кэша списка моделей.
func (s *Server) adminTTSModels(w http.ResponseWriter, r *http.Request) {
	var out []proxy.ModelEntry
	for _, e := range s.mc.Entries(r.Context(), "") {
		if e.Balance || ttsLooksLike(e.ID) {
			out = append(out, e)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"object": "list", "data": out})
}

// adminTTSVoices — голоса провайдера: прямой GET {baseurl}/voices апстрима
// (таймаут 10 с; не JSON/ошибка — пустой список, поле остаётся текстовым).
func (s *Server) adminTTSVoices(w http.ResponseWriter, r *http.Request) {
	provider := strings.TrimSpace(r.URL.Query().Get("provider"))
	up, ok := s.Upstream(provider)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": fmt.Sprintf("провайдер %q не найден", provider)})
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, strings.TrimSuffix(up.BaseURL, "/")+"/voices", nil)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": err.Error()})
		return
	}
	if up.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+up.APIKey)
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"error": fmt.Sprintf("апстрим %s недоступен: %v", up.BaseURL, err), "voices": []any{}})
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out map[string]any
	if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &out) != nil || out == nil {
		writeJSON(w, http.StatusOK, map[string]any{"voices": []any{}, "note": fmt.Sprintf("апстрим не отдал список голосов (%d)", resp.StatusCode)})
		return
	}
	if out["voices"] == nil {
		out["voices"] = []any{}
	}
	out["provider"] = provider
	writeJSON(w, http.StatusOK, out)
}

// adminTTSSpeech — синтез: тело JSON — то же, что уйдёт в /v1/audio/speech
// (model вида provider/model, input, voice, instructions, speed, response_format).
func (s *Server) adminTTSSpeech(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "не читается тело: " + err.Error()})
		return
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "тело не JSON: " + err.Error()})
		return
	}
	// ответ по умолчанию — wav в исходном темпе (слушаем «как есть»), если не задан
	if _, ok := payload["response_format"]; !ok {
		payload["response_format"] = "wav"
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "/v1/audio/speech", strings.NewReader(string(b)))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
		return
	}
	req.Header.Set("Content-Type", "application/json")
	w.Header().Set("X-Accel-Buffering", "no")
	if err := proxy.Chat(w, req, s, s.log, nil, "", nil); err != nil {
		var perr proxy.Err
		if errors.As(err, &perr) {
			proxy.WriteError(w, perr.Code, "%s", perr.Msg)
			return
		}
		s.log.Warnf("admin tts: %v", err)
		proxy.WriteError(w, http.StatusBadGateway, "проксирование не удалось: %v", err)
	}
}
