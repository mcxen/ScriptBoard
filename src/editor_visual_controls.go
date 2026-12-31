package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
)

// visualComponentContent renders only the data items editor for Tab 0 (内容).
func (a *app) visualComponentContent(compact bool) {
	p := pal()
	cfg := a.visual.cfg
	ui.Column().Style(s.Gap(12), s.Padding(14), s.Radius(radControl+2), s.BorderWidth(1), s.BorderColor(p.hairline)).Children(func() {
		switch cfg.Type {
		case "progressBar":
			a.visualProgressItems(cfg, tr("进度条目"), tr("+ 添加进度项"))
		case "progressRing":
			a.visualProgressItems(cfg, tr("圆环条目"), tr("+ 添加圆环项"))
		case "donut":
			a.visualDonutItems(cfg)
		case "checklist":
			a.visualChecklistControls(cfg)
		case "kv":
			a.visualKVControls(cfg)
		case "countdown":
			a.visualCountdownControls(cfg)
		case "clock":
			a.visualClockZones(cfg)
		case "contrib":
			label(tr("打卡热力格数据"))
			hint(tr("当前展示近 12 周示例打卡数据；可在「样式」调整颜色与单位，或在「源码」接入真实数据"))
		case "table":
			a.visualTableItems(cfg)
		case "bento":
			a.visualBentoControls(cfg)
		case "line":
			a.visualLineItems(cfg)
		}
	})
	_ = compact
}

// visualComponentStyle renders only the component-specific style controls for
// Tab 1 (样式). Components without extra style knobs (such as checklist, kv,
// countdown) skip this box and show only Card Display.
func (a *app) visualComponentStyle(compact bool) {
	p := pal()
	cfg := a.visual.cfg
	switch cfg.Type {
	case "checklist", "kv", "countdown", "bento":
		return
	}
	ui.Column().Style(s.Gap(12), s.Padding(14), s.Radius(radControl+2), s.BorderWidth(1), s.BorderColor(p.hairline)).Children(func() {
		switch cfg.Type {
		case "progressBar":
			a.visualProgressBarStyle(cfg)
		case "progressRing":
			a.visualProgressRingStyle(cfg)
		case "donut":
			a.visualDonutStyle(cfg)
		case "clock":
			a.visualClockStyle(cfg)
		case "contrib":
			a.visualContribControls(cfg)
		case "table":
			a.visualTableStyle(cfg)
		case "line":
			a.visualLineStyle(cfg)
		}
	})
	_ = compact
}

func (a *app) colorSwatchRow(current *string, onChange func()) {
	p := pal()
	ui.Row().Style(s.Gap(6), s.Align(s.Center), s.Wrap(true)).Children(func() {
		for _, hex := range visualSwatches {
			hex := hex
			sel := strings.EqualFold(*current, hex)
			attrs := []s.Attr{s.Width(18), s.Height(18), s.Radius(9), s.Background(s.Hex(hex)), s.Cursor(s.CursorPointer)}
			if sel {
				attrs = append(attrs, s.BorderWidth(2), s.BorderColor(p.text))
			}
			ui.ButtonBase().Style(attrs...).OnClick(func() {
				*current = hex
				onChange()
			})
		}
	})
}

func (a *app) visualProgressBarStyle(cfg *visualConfig) {
	label(tr("进度条样式"))
	styles := []string{"neon", "matrix", "gradient", "solid", "segmented"}
	styleIdx := indexOf(styles, cfg.Bar.Style, 0)
	tracks := []string{"dark", "tint", "neutral", "none"}
	trackIdx := indexOf(tracks, cfg.Bar.Track, 0)
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}

	ui.Row().Style(s.Gap(14), s.Wrap(true)).Children(func() {
		field(tr("进度条风格"), "", func() {
			choose(&styleIdx, func() {
				cfg.Bar.Style = styles[styleIdx]
				if (cfg.Bar.Style == "neon" || cfg.Bar.Style == "matrix") && cfg.Bar.Track == "" {
					cfg.Bar.Track = "dark"
				}
				if cfg.Bar.Style == "matrix" && cfg.Bar.Height < 28 {
					cfg.Bar.Height = 0
				} else if cfg.Bar.Style != "matrix" && cfg.Bar.Height > 24 {
					cfg.Bar.Height = 10
				}
				apply()
			}, tr("霓虹灯"), tr("点阵灯"), tr("渐变"), tr("纯色"), tr("分段"))
		})
		field(tr("底槽样式"), "", func() {
			choose(&trackIdx, func() {
				cfg.Bar.Track = tracks[trackIdx]
				apply()
			}, tr("深色"), tr("同色"), tr("浅灰"), tr("无"))
		})
	})

	ui.Row().Style(s.Gap(16), s.Align(s.Start), s.Wrap(true)).Children(func() {
		if cfg.Bar.Style == "matrix" {
			h := float64(cfg.Bar.Height)
			if h <= 0 {
				h = 62
			}
			field(fmt.Sprintf(tr("高度 %d"), int(h)), "", func() {
				slider(&h, 36, 96, func() {
					cfg.Bar.Height = float32(h)
					apply()
				}).Style(s.Width(120))
			})
			rows := float64(cfg.Bar.Rows)
			if rows <= 0 {
				rows = 7
			}
			field(fmt.Sprintf(tr("点阵行数 %d"), int(rows)), "", func() {
				slider(&rows, 3, 10, func() {
					cfg.Bar.Rows = int(rows)
					apply()
				}).Style(s.Width(110))
			})
		} else {
			h := float64(cfg.Bar.Height)
			if h <= 0 {
				h = 10
			}
			field(fmt.Sprintf(tr("高度 %d"), int(h)), "", func() {
				slider(&h, 6, 20, func() {
					cfg.Bar.Height = float32(h)
					apply()
				}).Style(s.Width(120))
			})
		}
		if cfg.Bar.Style == "neon" || cfg.Bar.Style == "matrix" || cfg.Bar.Style == "segmented" {
			g := float64(cfg.Bar.Glow)
			if g <= 0 {
				g = 1.0
			}
			field(fmt.Sprintf(tr("发光强度 %.1f"), g), "", func() {
				slider(&g, 0.3, 1.5, func() {
					cfg.Bar.Glow = float32(g)
					apply()
				}).Style(s.Width(120))
			})
		}
		if cfg.Bar.Style == "segmented" {
			seg := float64(cfg.Bar.Segments)
			if seg <= 0 {
				seg = 10
			}
			field(fmt.Sprintf(tr("分段数 %d"), int(seg)), "", func() {
				slider(&seg, 4, 24, func() {
					cfg.Bar.Segments = int(seg)
					apply()
				}).Style(s.Width(110))
			})
		}
		if cfg.Bar.Style == "matrix" {
			stacked := matrixIsStacked(&engine.ProgressBar{Items: cfg.Progress, BarStyle: cfg.Bar}, cfg.Progress)
			field(tr("合并点阵"), "", func() {
				ui.Row().Style(s.Align(s.Center), s.Height(26)).Children(func() {
					toggle(&stacked, func() {
						v := stacked
						cfg.Bar.Stacked = &v
						apply()
					})
				})
			})
			anim := cfg.Bar.Animate == nil || *cfg.Bar.Animate
			field(tr("呼吸流光"), "", func() {
				ui.Row().Style(s.Align(s.Center), s.Height(26)).Children(func() {
					toggle(&anim, func() {
						v := anim
						cfg.Bar.Animate = &v
						apply()
					})
				})
			})
		}
		field(tr("隐藏数值标签"), "", func() {
			ui.Row().Style(s.Align(s.Center), s.Height(26)).Children(func() {
				toggle(&cfg.Bar.HideLabel, apply)
			})
		})
	})
}

func (a *app) visualProgressItems(cfg *visualConfig, heading, addLabel string) {
	p := pal()
	label(heading)
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	for i := range cfg.Progress {
		i := i
		it := &cfg.Progress[i]
		ui.Column().Key(fmt.Sprintf("pb-%d", i)).Style(s.Gap(6), s.Padding(10), s.Radius(radControl), s.Background(p.chip)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				textInput(&it.Name, tr("名称"), a.applyVisualConfig).Style(s.Grow(1), s.MinWidth(0))
				textInput(&it.Unit, tr("单位"), a.applyVisualConfig).Style(s.Width(68))
				if len(cfg.Progress) > 1 {
					actionIcon(icon("x"), tr("删除"), false).OnClick(func() {
						if i >= 0 && i < len(cfg.Progress) && len(cfg.Progress) > 1 {
							cfg.Progress = append(cfg.Progress[:i], cfg.Progress[i+1:]...)
							apply()
						}
					})
				}
			})
			// Keep the numeric text and both step buttons together when the
			// inspector is narrow. Fractional goals must survive a round trip.
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Wrap(true), s.Gap(10)).Children(func() {
				numeric := func(name string, value *float64) {
					step := 1.0
					if *value != float64(int64(*value)) {
						step = 0.1
					}
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Text(name).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
						numberInput(value, 0, 1e9, step, a.applyVisualConfig).Label(name)
					})
				}
				numeric(tr("当前"), &it.Value)
				numeric(tr("目标"), &it.Max)
			})
			a.colorSwatchRow(&it.Color, apply)
		})
	}
	ui.Row().Children(func() {
		btn(addLabel).OnClick(func() {
			col := visualSwatches[len(cfg.Progress)%len(visualSwatches)]
			cfg.Progress = append(cfg.Progress, engine.Progress{Name: fmt.Sprintf(tr("目标 %d"), len(cfg.Progress)+1), Value: 60, Max: 100, Color: col})
			apply()
		})
	})
}

func (a *app) visualProgressRingStyle(cfg *visualConfig) {
	label(tr("完成度环样式"))
	layouts := []string{"row", "concentric"}
	layIdx := indexOf(layouts, cfg.Ring.Layout, 0)
	fills := []string{"gradient", "solid", "matrix"}
	fillIdx := indexOf(fills, cfg.Ring.Fill, 0)
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	ui.Row().Style(s.Gap(14), s.Wrap(true)).Children(func() {
		field(tr("排列方式"), "", func() {
			choose(&layIdx, func() {
				cfg.Ring.Layout = layouts[layIdx]
				apply()
			}, tr("并排"), tr("同心圆"))
		})
		field(tr("填充方式"), "", func() {
			choose(&fillIdx, func() {
				cfg.Ring.Fill = fills[fillIdx]
				apply()
			}, tr("渐变"), tr("纯色"), tr("点阵灯"))
		})
	})
}

func (a *app) visualDonutStyle(cfg *visualConfig) {
	label(tr("环形占比样式"))
	styles := []string{"", "matrix"}
	stIdx := indexOf(styles, cfg.Donut.Style, 0)
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	ui.Row().Style(s.Gap(10), s.Wrap(true), s.Align(s.Start)).Children(func() {
		field(tr("风格"), "", func() {
			choose(&stIdx, func() {
				cfg.Donut.Style = styles[stIdx]
				apply()
			}, tr("经典"), tr("点阵灯"))
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(120)).Children(func() {
			field(tr("中心文字"), "", func() {
				textInput(&cfg.Donut.Center, tr("留空显示合计"), func() { a.applyVisualConfig() })
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(120)).Children(func() {
			field(tr("中心说明"), "", func() {
				textInput(&cfg.Donut.Sub, tr("例如 总计"), func() { a.applyVisualConfig() })
			})
		})
		if cfg.Donut.Style != "matrix" {
			field(tr("霓虹微光"), "", func() {
				ui.Row().Style(s.Align(s.Center), s.Height(32)).Children(func() {
					toggle(&cfg.Donut.Neon, apply)
				})
			})
		}
	})
}

func (a *app) visualDonutItems(cfg *visualConfig) {
	p := pal()
	label(tr("分类条目"))
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	for i := range cfg.Slices {
		i := i
		sl := &cfg.Slices[i]
		ui.Column().Key(fmt.Sprintf("dn-%d", i)).Style(s.Gap(6), s.Padding(10), s.Radius(radControl), s.Background(p.chip)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(100)).Children(func() {
					textInput(&sl.Name, tr("分类名"), func() { a.applyVisualConfig() })
				})
				numberInput(&sl.Value, 0, 1e9, 10, a.applyVisualConfig)
				textInput(&sl.Unit, tr("单位"), func() { a.applyVisualConfig() }).Style(s.Width(60))
				if len(cfg.Slices) > 1 {
					actionIcon(icon("x"), tr("删除"), false).OnClick(func() {
						if i >= 0 && i < len(cfg.Slices) && len(cfg.Slices) > 1 {
							cfg.Slices = append(cfg.Slices[:i], cfg.Slices[i+1:]...)
							apply()
						}
					})
				}
			})
			a.colorSwatchRow(&sl.Color, apply)
		})
	}
	btn(tr("+ 添加分类")).OnClick(func() {
		col := visualSwatches[len(cfg.Slices)%len(visualSwatches)]
		cfg.Slices = append(cfg.Slices, engine.Slice{Name: fmt.Sprintf(tr("分类 %d"), len(cfg.Slices)+1), Value: 100, Color: col})
		apply()
	})
}

func (a *app) visualChecklistControls(cfg *visualConfig) {
	p := pal()
	label(tr("待办清单条目"))
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	for i := range cfg.Checklist {
		i := i
		it := &cfg.Checklist[i]
		ui.Column().Key(fmt.Sprintf("cl-%d", i)).Style(s.Gap(6), s.Padding(10), s.Radius(radControl), s.Background(p.chip)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				toggle(&it.Done, apply)
				ui.Row().Style(s.Grow(1), s.MinWidth(120)).Children(func() {
					textInput(&it.Label, tr("待办内容"), func() { a.applyVisualConfig() })
				})
				textInput(&it.Badge, tr("标签"), func() { a.applyVisualConfig() }).Style(s.Width(80))
				if len(cfg.Checklist) > 1 {
					actionIcon(icon("x"), tr("删除"), false).OnClick(func() {
						if i >= 0 && i < len(cfg.Checklist) && len(cfg.Checklist) > 1 {
							cfg.Checklist = append(cfg.Checklist[:i], cfg.Checklist[i+1:]...)
							apply()
						}
					})
				}
			})
		})
	}
	btn(tr("+ 添加待办")).OnClick(func() {
		cfg.Checklist = append(cfg.Checklist, engine.CheckItem{Label: tr("新待办事项")})
		apply()
	})
}

func (a *app) visualKVControls(cfg *visualConfig) {
	p := pal()
	label(tr("状态面板指标"))
	statuses := []string{"ok", "warn", "err", "info"}
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	for i := range cfg.KV {
		i := i
		it := &cfg.KV[i]
		stIdx := indexOf(statuses, it.Status, 0)
		ui.Column().Key(fmt.Sprintf("kv-%d", i)).Style(s.Gap(6), s.Padding(10), s.Radius(radControl), s.Background(p.chip)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(100)).Children(func() {
					textInput(&it.Label, tr("名称"), func() { a.applyVisualConfig() })
				})
				textInput(&it.Value, tr("数值"), func() { a.applyVisualConfig() }).Style(s.Width(90))
				textInput(&it.Badge, tr("标签"), func() { a.applyVisualConfig() }).Style(s.Width(72))
				if len(cfg.KV) > 1 {
					actionIcon(icon("x"), tr("删除"), false).OnClick(func() {
						if i >= 0 && i < len(cfg.KV) && len(cfg.KV) > 1 {
							cfg.KV = append(cfg.KV[:i], cfg.KV[i+1:]...)
							apply()
						}
					})
				}
			})
			choose(&stIdx, func() {
				it.Status = statuses[stIdx]
				apply()
			}, tr("正常"), tr("警告"), tr("异常"), tr("信息"))
		})
	}
	btn(tr("+ 添加指标")).OnClick(func() {
		cfg.KV = append(cfg.KV, engine.KVItem{Label: tr("新指标"), Value: "OK", Status: "ok"})
		apply()
	})
}

func (a *app) visualCountdownControls(cfg *visualConfig) {
	p := pal()
	label(tr("倒计时目标"))
	styles := []string{"neon", "gradient", "solid"}
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	for i := range cfg.Countdown {
		i := i
		it := &cfg.Countdown[i]
		stIdx := indexOf(styles, it.Style, 0)
		ui.Column().Key(fmt.Sprintf("cd-%d", i)).Style(s.Gap(6), s.Padding(10), s.Radius(radControl), s.Background(p.chip)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Row().Style(s.Grow(1), s.MinWidth(110)).Children(func() {
					textInput(&it.Label, tr("事件名"), func() { a.applyVisualConfig() })
				})
				textInput(&it.Target, "YYYY-MM-DD", func() { a.applyVisualConfig() }).Style(s.Width(120))
				textInput(&it.Start, tr("开始日期(可选)"), func() { a.applyVisualConfig() }).Style(s.Width(120))
				if len(cfg.Countdown) > 1 {
					actionIcon(icon("x"), tr("删除"), false).OnClick(func() {
						if i >= 0 && i < len(cfg.Countdown) && len(cfg.Countdown) > 1 {
							cfg.Countdown = append(cfg.Countdown[:i], cfg.Countdown[i+1:]...)
							apply()
						}
					})
				}
			})
			ui.Row().Style(s.Gap(10), s.Align(s.Center), s.Wrap(true)).Children(func() {
				choose(&stIdx, func() {
					it.Style = styles[stIdx]
					apply()
				}, tr("霓虹灯"), tr("渐变"), tr("纯色"))
				a.colorSwatchRow(&it.Color, apply)
			})
		})
	}
	btn(tr("+ 添加倒计时")).OnClick(func() {
		col := visualSwatches[len(cfg.Countdown)%len(visualSwatches)]
		cfg.Countdown = append(cfg.Countdown, engine.CountdownItem{Label: tr("新纪念日"), Target: fmt.Sprintf("%d-12-31", a.now().Year()), Color: col, Style: "neon"})
		apply()
	})
}

func (a *app) visualClockStyle(cfg *visualConfig) {
	label(tr("时钟样式"))
	styles := []string{"analog", "digital", "matrix", "world"}
	stIdx := indexOf(styles, cfg.Clock.Style, 0)
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	ui.Row().Style(s.Gap(14), s.Align(s.Start), s.Wrap(true)).Children(func() {
		field(tr("表盘风格"), "", func() {
			choose(&stIdx, func() {
				cfg.Clock.Style = styles[stIdx]
				apply()
			}, tr("指针表盘"), tr("数字"), tr("点阵灯"), tr("世界时钟"))
		})
		field(tr("霓虹发光"), "", func() {
			ui.Row().Style(s.Align(s.Center), s.Height(28)).Children(func() {
				toggle(&cfg.Clock.Neon, apply)
			})
		})
		field(tr("显示秒"), "", func() {
			ui.Row().Style(s.Align(s.Center), s.Height(28)).Children(func() {
				toggle(&cfg.Clock.Seconds, apply)
			})
		})
	})
	field(tr("主题色"), "", func() {
		a.colorSwatchRow(&cfg.Clock.Color, apply)
	})
}

func (a *app) visualClockZones(cfg *visualConfig) {
	p := pal()
	label(tr("世界时区列表"))
	if cfg.Clock.Style != "world" {
		hint(tr("当前为单表盘模式；可在「样式」切换为「世界时钟」以展示下方多时区"))
	}
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	for i := range cfg.Clock.Zones {
		i := i
		z := &cfg.Clock.Zones[i]
		ui.Row().Key(fmt.Sprintf("tz-%d", i)).Style(s.Wrap(true), s.Gap(8), s.Align(s.Center), s.Padding(6, 10), s.Radius(radControl), s.Background(p.chip)).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(100)).Children(func() {
				textInput(&z.Label, tr("城市名"), func() { a.applyVisualConfig() })
			})
			ui.Text("UTC").Style(s.FontSize(fsTiny), s.TextColor(p.muted))
			numberInput(&z.Offset, -12, 14, 1, a.applyVisualConfig)
			if len(cfg.Clock.Zones) > 1 {
				actionIcon(icon("x"), tr("删除"), false).OnClick(func() {
					if i >= 0 && i < len(cfg.Clock.Zones) && len(cfg.Clock.Zones) > 1 {
						cfg.Clock.Zones = append(cfg.Clock.Zones[:i], cfg.Clock.Zones[i+1:]...)
						apply()
					}
				})
			}
		})
	}
	btn(tr("+ 添加时区")).OnClick(func() {
		cfg.Clock.Zones = append(cfg.Clock.Zones, engine.ClockZone{Label: tr("新加坡"), Offset: 8})
		apply()
	})
}

func (a *app) visualContribControls(cfg *visualConfig) {
	label(tr("打卡热力格样式"))
	styles := []string{"", "matrix"}
	stIdx := indexOf(styles, cfg.Contrib.Style, 0)
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	ui.Row().Style(s.Gap(14), s.Align(s.Start), s.Wrap(true)).Children(func() {
		field(tr("风格"), "", func() {
			choose(&stIdx, func() {
				cfg.Contrib.Style = styles[stIdx]
				apply()
			}, tr("方块"), tr("点阵灯"))
		})
		field(tr("主题色"), "", func() {
			ui.Row().Style(s.Align(s.Center), s.Height(32)).Children(func() {
				a.colorSwatchRow(&cfg.Contrib.Color, apply)
			})
		})
		if cfg.Contrib.Style != "matrix" {
			field(tr("高亮边框"), "", func() {
				ui.Row().Style(s.Align(s.Center), s.Height(32)).Children(func() {
					toggle(&cfg.Contrib.Neon, apply)
				})
			})
		}
		field(tr("单位"), "", func() {
			textInput(&cfg.Contrib.Unit, tr("次"), func() { a.applyVisualConfig() }).Style(s.Width(72))
		})
	})
}

func (a *app) visualLineItems(cfg *visualConfig) {
	label(tr("折线数据配置"))
	field(tr("系列名"), "", func() {
		textInput(&cfg.LineLabel, tr("例如 评分"), func() { a.applyVisualConfig() })
	})
	field(tr("数值序列（逗号分隔）"), "", func() {
		textInput(&cfg.LinePts, "10, 20, 18, 25", func() { a.applyVisualConfig() })
	})
}

func (a *app) visualLineStyle(cfg *visualConfig) {
	label(tr("折线样式"))
	field(tr("线条颜色"), "", func() {
		a.colorSwatchRow(&cfg.LineColor, func() {
			a.applyVisualConfig()
			a.refreshVisualForm()
		})
	})
}

func (a *app) visualTableStyle(cfg *visualConfig) {
	p := pal()
	label(tr("表格样式"))
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	ui.Row().Style(s.Gap(14), s.Align(s.Center), s.Wrap(true)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(tr("允许搜索")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			toggle(&cfg.Table.Searchable, apply)
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(tr("斑马纹")).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			toggle(&cfg.Table.Striped, apply)
		})
	})
}

func (a *app) visualTableItems(cfg *visualConfig) {
	label(tr("数据表格配置"))
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	if len(cfg.Table.Columns) == 0 {
		cfg.Table.Columns = []engine.TableColumn{{Title: tr("名称")}, {Title: tr("数值"), Align: "right", Format: "number"}}
		a.applyVisualConfig()
	}
	n := len(cfg.Table.Columns)
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		for j := range cfg.Table.Columns {
			j := j
			textInput(&cfg.Table.Columns[j].Title, tr("列名"), func() { a.applyVisualConfig() }).Key(fmt.Sprintf("vtcol-%d", j)).Style(s.Grow(1), s.MinWidth(70))
		}
		ui.Spacer().Style(s.Width(28))
	})
	for i := range cfg.Table.Rows {
		i := i
		for len(cfg.Table.Rows[i]) < n {
			cfg.Table.Rows[i] = append(cfg.Table.Rows[i], "")
		}
		ui.Row().Key(fmt.Sprintf("vtrow-%d", i)).Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			for j := 0; j < n; j++ {
				j := j
				textInput(&cfg.Table.Rows[i][j], "", func() { a.applyVisualConfig() }).Key(fmt.Sprintf("vtcell-%d-%d", i, j)).Style(s.Grow(1), s.MinWidth(70))
			}
			if len(cfg.Table.Rows) > 1 {
				actionIcon(icon("x"), tr("删除"), false).OnClick(func() {
					if i >= 0 && i < len(cfg.Table.Rows) && len(cfg.Table.Rows) > 1 {
						cfg.Table.Rows = append(cfg.Table.Rows[:i], cfg.Table.Rows[i+1:]...)
						apply()
					}
				})
			}
		})
	}
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		btn(tr("+ 添加一行")).OnClick(func() {
			cfg.Table.Rows = append(cfg.Table.Rows, make([]string, n))
			apply()
		})
		if len(cfg.Table.Columns) < 6 {
			btn(tr("+ 添加一列")).OnClick(func() {
				if len(cfg.Table.Columns) < 6 {
					cfg.Table.Columns = append(cfg.Table.Columns, engine.TableColumn{Title: fmt.Sprintf(tr("列 %d"), len(cfg.Table.Columns)+1)})
					apply()
				}
			})
		}
	})
}

func (a *app) visualBentoControls(cfg *visualConfig) {
	label(tr("Bento 看板配置"))
	apply := func() {
		a.applyVisualConfig()
		a.refreshVisualForm()
	}
	if cfg.Bento.Hero == nil {
		cfg.Bento.Hero = &engine.BentoHero{Label: "IPV4", Flag: "cn", Value: "203.0.113.10"}
	}
	h := cfg.Bento.Hero
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(100)).Children(func() {
			field(tr("顶部标签"), "", func() {
				textInput(&h.Label, "IPV4", func() { a.applyVisualConfig() })
			})
		})
		ui.Column().Style(s.Width(72)).Children(func() {
			field(tr("国旗代码"), "", func() {
				textInput(&h.Flag, "cn", func() { a.applyVisualConfig() })
			})
		})
		ui.Column().Style(s.Grow(2), s.MinWidth(140)).Children(func() {
			field(tr("主数值 / IP"), "", func() {
				textInput(&h.Value, "203.0.113.10", func() { a.applyVisualConfig() })
			})
		})
	})
	ui.Row().Style(s.Gap(8), s.Wrap(true)).Children(func() {
		ui.Column().Style(s.Grow(2), s.MinWidth(150)).Children(func() {
			field(tr("位置 / 副标题"), "", func() {
				textInput(&h.Location, "", func() { a.applyVisualConfig() })
			})
		})
		ui.Column().Style(s.Grow(1), s.MinWidth(120)).Children(func() {
			field(tr("属性说明"), "", func() {
				textInput(&h.Meta, "", func() { a.applyVisualConfig() })
			})
		})
	})

	if cfg.Bento.Probes == nil {
		cfg.Bento.Probes = &engine.BentoProbeGroup{Columns: 3}
	}
	pg := cfg.Bento.Probes
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		label(tr("探针子卡"))
		ui.Spacer()
		btn(tr("+ 添加探针")).OnClick(func() {
			pg.Items = append(pg.Items, engine.BentoProbe{
				Name: "Node", Icon: "cloudflare", Latency: 35,
				Dots: []int{34, 36, 35, 33, 37, 35, 34, 36, 35, 38, 34, 35},
			})
			apply()
		})
	})
	for i := range pg.Items {
		i := i
		it := &pg.Items[i]
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
			textInput(&it.Name, tr("名称"), a.applyVisualConfig).Key(fmt.Sprintf("bpn-%d", i)).Style(s.Grow(1), s.MinWidth(86))
			lat := float64(it.Latency)
			numberInput(&lat, -1, 9999, 5, func() {
				it.Latency = int(lat)
				a.applyVisualConfig()
			}).Key(fmt.Sprintf("bpl-%d", i))
			btn(tr("删")).Key(fmt.Sprintf("bpd-%d", i)).OnClick(func() {
				if i >= 0 && i < len(pg.Items) {
					pg.Items = append(pg.Items[:i], pg.Items[i+1:]...)
					apply()
				}
			})
		})
	}

	if cfg.Bento.Pills == nil {
		cfg.Bento.Pills = &engine.BentoPillGroup{Columns: 4}
	}
	plg := cfg.Bento.Pills
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		label(tr("汇总胶囊"))
		ui.Spacer()
		btn(tr("+ 添加胶囊")).OnClick(func() {
			plg.Items = append(plg.Items, engine.BentoPill{Flag: "us", Value: "192.0.2.1"})
			apply()
		})
	})
	for i := range plg.Items {
		i := i
		pl := &plg.Items[i]
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			textInput(&pl.Flag, "cn", func() { a.applyVisualConfig() }).Key(fmt.Sprintf("bplf-%d", i)).Style(s.Width(56))
			textInput(&pl.Value, "IP", func() { a.applyVisualConfig() }).Key(fmt.Sprintf("bplv-%d", i)).Style(s.Grow(1))
			textInput(&pl.Badge, tr("标签"), func() { a.applyVisualConfig() }).Key(fmt.Sprintf("bplb-%d", i)).Style(s.Width(80))
			btn(tr("删")).Key(fmt.Sprintf("bpld-%d", i)).OnClick(func() {
				if i >= 0 && i < len(plg.Items) {
					plg.Items = append(plg.Items[:i], plg.Items[i+1:]...)
					apply()
				}
			})
		})
	}
}
