package web

import (
	"fmt"
	"html"
)

var definitions = map[string]struct {
	Title       string
	Description string
	API         string
	Fields      [][2]string
	Controls    string
}{
	"night": {
		Title: "Night operations", Description: "台址夜次、天气许可和联控状态", API: "/api/night",
		Fields:   [][2]string{{"Night state", "night.state"}, {"Generation", "night.generation"}, {"Site", "site.name"}, {"Devices", "deviceCount"}},
		Controls: `<button onclick="send('/api/night/start',{})">Start night</button><button class="danger" onclick="send('/api/night/close',{})">Close night</button>`,
	},
	"mount": {
		Title: "Mount control", Description: "转台指向、运动代际和编码器状态", API: "/api/mount",
		Fields:   [][2]string{{"Mode", "mode"}, {"Azimuth", "azimuth"}, {"Altitude", "altitude"}, {"Generation", "generation"}},
		Controls: `<input id="az" value="125" aria-label="azimuth"><input id="alt" value="48" aria-label="altitude"><button onclick="send('/api/mount/slew',{target:'Manual',azimuth:Number(az.value),altitude:Number(alt.value)})">Slew</button><button onclick="send('/api/mount/park',{})">Park</button>`,
	},
	"dome": {
		Title: "Dome synchronization", Description: "缝口方位、锁销证据和 home revision", API: "/api/dome",
		Fields:   [][2]string{{"Mode", "state.mode"}, {"Shutter", "state.shutter"}, {"Latched", "state.latched"}, {"Home offset", "home.offset"}},
		Controls: `<button onclick="send('/api/dome/open',{})">Open shutter</button><input id="offset" value="2.5" aria-label="home offset"><button onclick="send('/api/dome/home',{offset:Number(offset.value)})">Rehome</button><button class="danger" onclick="send('/api/dome/close',{})">Close and latch</button>`,
	},
	"instruments": {
		Title: "Instrument exchange", Description: "焦面端口、旋转台租约和机械间隙", API: "/api/instruments",
		Fields:   [][2]string{{"Active owner", "owner"}, {"Pose side", "pose.pier_side"}, {"Pose revision", "pose.revision"}, {"Operations", "count"}},
		Controls: `<select id="port"><option>A</option><option>B</option></select><input id="instrument" value="spectrograph" aria-label="instrument"><button onclick="send('/api/instruments/change',{port:port.value,instrument:instrument.value})">Begin change</button><button onclick="send('/api/mount/flip',{})">Meridian flip</button>`,
	},
}

func Page(name string) (string, bool) {
	definition, ok := definitions[name]
	if !ok {
		return "", false
	}
	rows := ""
	for _, field := range definition.Fields {
		rows += `<div class="row"><span>` + html.EscapeString(field[0]) + `</span><strong data-field="` + html.EscapeString(field[1]) + `">--</strong></div>`
	}
	nav := ""
	for _, item := range Names() {
		class := ""
		if item == name {
			class = ` class="active"`
		}
		nav += `<a` + class + ` href="/` + item + `">` + item + `</a>`
	}
	page := `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>` + html.EscapeString(definition.Title) + `</title><style>` + ThemeCSS() + `</style></head><body><header><strong>AstroDome / SkyTrack</strong><nav>` + nav + `</nav></header><main><h1>` + html.EscapeString(definition.Title) + `</h1><p class="lead">` + html.EscapeString(definition.Description) + `</p><div class="grid"><section class="panel"><h2>Live state</h2><div class="rows">` + rows + `</div></section><section class="panel"><h2>JSON evidence</h2><pre id="output">Loading</pre></section></div><div class="controls">` + definition.Controls + `</div><div id="notice" class="status">Ready</div></main><script>` + Script(definition.API) + `</script></body></html>`
	return fmt.Sprintf("%s", page), true
}

func Names() []string {
	return []string{"night", "mount", "dome", "instruments"}
}
