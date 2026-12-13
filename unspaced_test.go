package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestContinuousText(t *testing.T) {
	source := "🚀" + strings.Repeat("調査報告", 140) + "小惑星探査機「はやぶさ２」のカプセルは、2020年12月6日に地球へ帰還しました。" + strings.Repeat("報告書", 170)
	p := Page{State: "readable", Text: source}
	queries := []string{"はやぶさ2 カプセル", "2020年12月6日", "地球 帰還", "探査機 惑星外", "はやぶさ20", "020年12月6日"}
	p.find(queries, false)
	for i, want := range []string{"terms", "terms", "terms", "partial", "none", "none"} {
		if p.Coverage[i].Match != want {
			t.Fatal(i, p.Coverage)
		}
	}
	for _, span := range p.Passages {
		if span.Start < 1 || span.End-span.Start > 480 || string([]rune(source)[span.Start:span.End]) != span.Text || !strings.Contains(span.Text, "はやぶさ２") {
			t.Fatal(span)
		}
	}
	p.find([]string{"はやぶさ2", "はやぶさ２", "2020年12月6日"}, true)
	if len(p.Passages) != 2 || p.Coverage[0].Match != "none" || p.Coverage[2].Match != "phrase" {
		t.Fatal(p.Coverage)
	}
	p.Text = "隼鳥２０号 battery20"
	p.find([]string{"隼鳥2", "battery2", "battery", "隼鳥20"}, false)
	if len(p.Passages) != 1 || p.Passages[0].Query != 4 {
		t.Fatal(p.Coverage)
	}
}

func TestContinuousPageAndTime(t *testing.T) {
	a, b := "🚀這是月球的影子。", "陽光照在地球上。"
	n, end := utf8.RuneCountInString(a), utf8.RuneCountInString(a+b)
	p := Page{State: "readable", Text: a + b, Units: []Unit{{1, 0, n}, {2, n, end}}}
	p.find([]string{"月球 地球", "陽光 地球"}, false)
	if len(p.Passages) != 2 || p.Coverage[0].Match != "partial" || p.Coverage[1].Match != "terms" || p.Passages[1].Page != 2 || p.Passages[1].Start != n {
		t.Fatal(p.Passages)
	}
	p.Units = nil
	p.Cues = []cue{{0, n, interval{100, 800}}, {n, end, interval{1000, 1900}}}
	p.find([]string{"陽光 地球"}, false)
	if len(p.Passages) != 1 || p.Passages[0].Kind != "terms" || p.Passages[0].Text != b || p.Passages[0].Time.Start != 1000 {
		t.Fatal(p.Passages)
	}
}
