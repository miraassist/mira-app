package main

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/miraassist/mira-app/internal/ha/structure"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/prompt"
)

// musicPlayers are the exposed Music Assistant players of the house
// structure (docs/spec/music-players.md).
func musicPlayers(snap structure.Snapshot) []music.Player {
	out := make([]music.Player, 0, len(snap.MusicPlayers))
	for id := range snap.MusicPlayers {
		area := snap.EntityArea[id]
		out = append(out, music.Player{Entity: id, Name: snap.EntityLabel[id], Names: snap.EntityNames[id],
			Area: area, AreaName: snap.AreaNames[area], Device: snap.EntityDevice[id],
			Manufacturer: snap.Devices[snap.EntityDevice[id]].Manufacturer,
			DeviceName:   string(snap.Devices[snap.EntityDevice[id]].Name), Model: snap.Devices[snap.EntityDevice[id]].Model})
	}
	return out
}

// mediaPlayers are every exposed media player of the house structure, of
// Music Assistant or not: the players the tool volume sets when Mira
// lowered none (docs/spec/music-players.md, decision 51; radio without
// Music Assistant plays on a satellite's speaker).
func mediaPlayers(snap structure.Snapshot) []music.Player {
	var out []music.Player
	for id := range snap.ExposedEntities {
		if !strings.HasPrefix(id, "media_player.") {
			continue
		}
		area := snap.EntityArea[id]
		out = append(out, music.Player{Entity: id, Name: snap.EntityLabel[id], Names: snap.EntityNames[id],
			Area: area, AreaName: snap.AreaNames[area], Device: snap.EntityDevice[id],
			Manufacturer: snap.Devices[snap.EntityDevice[id]].Manufacturer})
	}
	return out
}

// musicDevice is a device of the registry as music_move compares it with the
// players' devices: the name the integration gave it, not the user's
// (docs/spec/music-players.md, decision 50).
func musicDevice(snap structure.Snapshot, id string) (music.Device, bool) {
	d, ok := snap.Devices[id]
	return music.Device{Name: string(d.Name), Manufacturer: d.Manufacturer, Model: d.Model, ConfigurationURL: d.ConfigurationURL}, ok
}

// groupMembers is a player's attribute group_members: the players of its
// group, itself among them; empty when it is in none.
func groupMembers(attrs map[string]any) []string {
	list, _ := attrs["group_members"].([]any)
	out := make([]string, 0, len(list))
	for _, m := range list {
		if id, ok := m.(string); ok {
			out = append(out, id)
		}
	}
	return out
}

// placeInSong reads a player's media_position, media_position_updated_at
// and media_duration into st (docs/spec/music-players.md, part 8). A time
// that does not parse leaves a log line; the position is then taken as it is
// (decision 43).
func placeInSong(log *slog.Logger, entity string, attrs map[string]any, st *music.State) {
	st.Position, st.PositionKnown = attrs["media_position"].(float64)
	st.Duration, _ = attrs["media_duration"].(float64)
	at, ok := attrs["media_position_updated_at"].(string)
	if !ok || at == "" {
		return
	}
	t, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		log.Warn("music: media_position_updated_at does not parse; the position is taken as it is",
			"player", entity, "value", at, "error", err)
		return
	}
	st.PositionAt = t
}

// hiddenVolumeTool says whether a qualified tool name is one of Home
// Assistant's volume tools, which the tool volume replaces
// (docs/spec/music-players.md, decision 55). Home Assistant's MCP server
// names them with the domain before the intent
// (ha__media_player__HassSetVolume); the intent after the last "__" counts.
func hiddenVolumeTool(qualified string) bool {
	server, name := prompt.SplitQualifiedName(qualified)
	if i := strings.LastIndex(name, prompt.ServerSeparator); i >= 0 {
		name = name[i+len(prompt.ServerSeparator):]
	}
	return server == haServer && slices.Contains(music.HiddenHATools, name)
}

// musicItemData is music_assistant.play_media's data for an item by name:
// media_id, and media_type, artist and album when given
// (docs/spec/music-players.md, decisions 63 and 65).
func musicItemData(it music.Item) map[string]any {
	data := map[string]any{"media_id": it.Media}
	for key, v := range map[string]string{"media_type": it.Type, "artist": it.Artist, "album": it.Album} {
		if v != "" {
			data[key] = v
		}
	}
	return data
}

// hiddenPlayTool says whether a qualified tool name is Home Assistant's
// play_media or search_media while there is a Music Assistant player:
// music_play replaces them then (docs/spec/music-players.md, decisions 59
// and 64). As for the volume tools, the
// part after the last "__" counts.
func hiddenPlayTool(players func() bool) func(string) bool {
	return func(qualified string) bool {
		server, name := prompt.SplitQualifiedName(qualified)
		if i := strings.LastIndex(name, prompt.ServerSeparator); i >= 0 {
			name = name[i+len(prompt.ServerSeparator):]
		}
		return server == haServer && slices.Contains(music.HiddenMediaTools, name) && players()
	}
}

// playerLabel is the name a player goes by: its own, or for one that is not
// exposed (a satellite's speaker, docs/spec/music-players.md, decision 79)
// its device's; "" for none.
func playerLabel(snap structure.Snapshot, entity string) string {
	if name := snap.EntityLabel[entity]; name != "" {
		return name
	}
	return snap.Devices[snap.Entities[entity].DeviceID].DisplayName()
}

// duckOptions connect ducking (docs/spec/music-players.md, part 7) to Home
// Assistant: the satellites' states from subscribe_entities filtered to the
// domain assist_satellite, the players' volumes from a read filtered to them.
func (a *app) duckOptions(snapshot func() structure.Snapshot) music.DuckOptions {
	return music.DuckOptions{
		Logger:  a.log,
		Players: func() []music.Player { return musicPlayers(snapshot()) },
		Satellite: func(entity string) string {
			snap := snapshot()
			e := snap.Entities[entity]
			if e.AreaID != "" {
				return e.AreaID
			}
			return snap.DeviceArea[e.DeviceID]
		},
		Named:   func(name, area string) []string { return snapshot().ResolveName(name, area) },
		Label:   func(entity string) string { return playerLabel(snapshot(), entity) },
		Media:   func() []music.Player { return mediaPlayers(snapshot()) },
		Speaker: a.speakerOf,
		Area:    func(name string) string { return snapshot().ResolveArea(name) },
		Watch: func(ctx context.Context, changed func()) (func() map[string]string, func(), error) {
			w, err := a.ha.WatchStates(ctx, haws.StateFilter{Domains: []string{"assist_satellite"}}, changed)
			if err != nil {
				return nil, nil, err
			}
			states := func() map[string]string {
				out := map[string]string{}
				for _, s := range w.States() {
					out[s.EntityID] = s.State
				}
				return out
			}
			return states, w.Stop, nil
		},
		Volumes: func(ctx context.Context, entities []string) (map[string]music.Volume, error) {
			states, err := a.ha.GetStates(ctx, haws.StateFilter{EntityIDs: entities})
			if err != nil {
				return nil, err
			}
			out := map[string]music.Volume{}
			for _, s := range states {
				level, ok := s.Attributes["volume_level"].(float64)
				out[s.EntityID] = music.Volume{State: s.State, Level: level, Known: ok}
			}
			return out, nil
		},
		SetVolume: func(ctx context.Context, entity string, level float64) error {
			return a.ha.CallService(ctx, "media_player", "volume_set", map[string]any{"volume_level": level},
				&haws.Target{EntityID: []string{entity}})
		},
	}
}
