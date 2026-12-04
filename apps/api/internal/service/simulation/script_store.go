package simulation

import (
	"compress/gzip"
	"embed"
	"encoding/json"
	"fmt"
	"math/rand"
	"path"
	"strings"
	"sync"
)

//go:embed data/*.json.gz
var scriptDataFS embed.FS

// ScriptStore holds the in-memory index of pre-generated simulation scripts.
type ScriptStore struct {
	byID        map[int]*DayScript
	byStoryType map[string][]*DayScript
}

var (
	scriptStoreOnce sync.Once
	cachedStore     *ScriptStore
	cachedStoreErr  error
)

// LoadScriptStore lazily loads and indexes all embedded gzipped simulation scripts once.
func LoadScriptStore() (*ScriptStore, error) {
	scriptStoreOnce.Do(func() {
		entries, err := scriptDataFS.ReadDir("data")
		if err != nil {
			cachedStoreErr = fmt.Errorf("read embedded script dir: %w", err)
			return
		}

		store := &ScriptStore{
			byID:        make(map[int]*DayScript, 30000),
			byStoryType: make(map[string][]*DayScript, 5),
		}

		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json.gz") {
				continue
			}

			filePath := path.Join("data", entry.Name())
			scripts, err := readGzippedScripts(filePath)
			if err != nil {
				cachedStoreErr = err
				return
			}

			for i := range scripts {
				script := &scripts[i]
				store.byID[script.ID] = script
				store.byStoryType[script.Kind] = append(store.byStoryType[script.Kind], script)
			}
		}

		cachedStore = store
	})

	return cachedStore, cachedStoreErr
}

func readGzippedScripts(filePath string) ([]DayScript, error) {
	f, err := scriptDataFS.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open embedded script file %s: %w", filePath, err)
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("gzip reader %s: %w", filePath, err)
	}
	defer gz.Close()

	var scripts []DayScript
	if err := json.NewDecoder(gz).Decode(&scripts); err != nil {
		return nil, fmt.Errorf("decode scripts %s: %w", filePath, err)
	}
	return scripts, nil
}

// Get returns the script with the given numeric ID.
func (s *ScriptStore) Get(id int) (*DayScript, bool) {
	script, ok := s.byID[id]
	return script, ok
}

// PickKind selects a random script of the given story type using rng.
// Example return value:
//
//	&DayScript{
//		ID:     42,
//		ForWho: "agent",
//		Kind:   "agent_good",
//		Steps:  []ScriptStep{{StepNum: 1, OffsetMin: 12, StatusSlug: "just_arrived", ...}, ...},
//	}, true
func (s *ScriptStore) PickKind(rng *rand.Rand, storyType string) (*DayScript, bool) {
	list := s.byStoryType[storyType]
	if len(list) == 0 {
		return nil, false
	}
	return list[rng.Intn(len(list))], true
}

// CountByKind returns a snapshot of loaded script counts grouped by story type.
func (s *ScriptStore) CountByKind() map[string]int {
	counts := make(map[string]int, len(s.byStoryType))
	for storyType, list := range s.byStoryType {
		counts[storyType] = len(list)
	}
	return counts
}

// RenderScriptText substitutes runtime PU/supervisor placeholders into a script title or message.
func RenderScriptText(tpl, puCode, puName, ward, lga, state, area, tier, form string) string {
	if tpl == "" {
		return ""
	}
	replacer := strings.NewReplacer(
		"{pu_code}", puCode,
		"{pu_name}", puName,
		"{ward}", ward,
		"{lga}", lga,
		"{state}", state,
		"{area}", area,
		"{tier}", tier,
		"{form}", form,
	)
	return replacer.Replace(tpl)
}
