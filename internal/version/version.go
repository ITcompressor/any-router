// Package version — версия any-router и метаданные сборки (механика zeph/ralph):
// переменные пакета, Commit/BuildTime вкачиваются через -ldflags при сборке
// (any_router_ldflags), дефолты означают «собрано без метаданных»
// (go build/run напрямую). Печатается `any-router version`, отдаётся в
// GET /api/version и показывается в топбаре админки.
package version

import "fmt"

var (
	// Version — версия any-router. Переменная (не константа):
	// переопределяется -ldflags при сборке; повышать при каждом изменении,
	// затрагивающем CLI.
	// v0.4.0 — TTS: маршрут POST /v1/audio/speech (синтез речи OpenAI Audio API —
	// провайдер TTS-сервиса soft/tts; бинарный ответ апстрима и его заголовки клиенту
	// как есть, ожидание заголовка апстрима до 30 минут, тело не пишется в Langfuse);
	// вкладка админки «TTS» (модели TTS из кэша, голоса провайдера, фильтр по
	// провайдеру, синтез с плеером — /admin/api/tts/{models,voices,speech}); пример
	// curl в «Примерах вызова» для qwen3-tts
	// v0.3.1 — auto-aliases for Windows/UNC llama.cpp path ids
	Version = "v0.4.0"
	// Commit и BuildTime — метаданные сборки (-ldflags при сборке).
	Commit    = "dev"
	BuildTime = "unknown"
)

// String — «Version (commit, time)»; без метаданных — просто Version.
func String() string {
	if Commit == "dev" && BuildTime == "unknown" {
		return Version
	}
	return fmt.Sprintf("%s (%s, %s)", Version, Commit, BuildTime)
}

// Short — версия + commit для веб-морды (время сборки не показываем).
func Short() string {
	if Commit == "dev" {
		return Version
	}
	return Version + " (" + Commit + ")"
}
