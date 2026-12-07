package co_battle_target_recognition

import (
	"slices"
	"testing"
)

// TestDefaultTargets 默认目标列表应包含"神秘妖怪",无需通过 add 添加
func TestDefaultTargets(t *testing.T) {
	if !slices.Contains(defaultTargets, "神秘妖怪") {
		t.Fatalf("默认目标列表应包含神秘妖怪,实际为: %v", defaultTargets)
	}
}

// TestEnsureTargetsLocked 零值识别器首次使用时目标列表应初始化为默认目标
func TestEnsureTargetsLocked(t *testing.T) {
	r := &CoBattleTargetRecognition{}
	r.mu.Lock()
	r.ensureTargetsLocked()
	targets := slices.Clone(r.targets)
	r.mu.Unlock()

	if !slices.Contains(targets, "神秘妖怪") {
		t.Fatalf("初始化后目标列表应包含神秘妖怪,实际为: %v", targets)
	}
}

// TestGetTargets 未添加任何目标时也能拿到默认目标
func TestGetTargets(t *testing.T) {
	r := &CoBattleTargetRecognition{}
	if got := r.GetTargets(); !slices.Contains(got, "神秘妖怪") {
		t.Fatalf("GetTargets 应返回默认目标,实际为: %v", got)
	}
}

// TestClearTargets 清除后应恢复默认目标,而不是变成空列表
func TestClearTargets(t *testing.T) {
	r := &CoBattleTargetRecognition{}
	r.mu.Lock()
	r.ensureTargetsLocked()
	r.targets = append(r.targets, "其他妖怪")
	r.mu.Unlock()

	r.ClearTargets()

	got := r.GetTargets()
	if slices.Contains(got, "其他妖怪") {
		t.Fatalf("ClearTargets 应清除添加的目标,实际为: %v", got)
	}
	if !slices.Contains(got, "神秘妖怪") {
		t.Fatalf("ClearTargets 后应保留默认目标,实际为: %v", got)
	}
}

func TestMatchTargets(t *testing.T) {
	cases := []struct {
		name       string
		targets    []string
		targetName string
		want       bool
	}{
		{"识别到神秘妖怪", defaultTargets, "神秘妖怪", true},
		{"识别结果附带多余文字", defaultTargets, "神秘妖怪碎片", true},
		{"识别到其他妖怪", defaultTargets, "茨木童子", false},
		{"空目标列表", nil, "神秘妖怪", false},
		{"空识别结果", defaultTargets, "", false},
		{"命中添加的目标", []string{"神秘妖怪", "茨木童子"}, "茨木童子", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := matchTargets(c.targets, c.targetName); got != c.want {
				t.Fatalf("matchTargets(%v, %q) = %v, 期望 %v", c.targets, c.targetName, got, c.want)
			}
		})
	}
}
