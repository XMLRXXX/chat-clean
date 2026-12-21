//go:build windows

package main

import "testing"

// 最小窗口尺寸按设计外框来，设计客户区 1000×780 下主界面与设置页必须完整落在卡片内。
func TestDesignLayoutFitsClient(t *testing.T) {
	a := &app{scale: 1}
	cr := rect{0, 0, designW, designH}

	mg := a.mainGeo(cr)
	if mg.status.Bottom > mg.left.Bottom {
		t.Fatalf("主界面状态行超出左卡：bottom=%d cardBottom=%d", mg.status.Bottom, mg.left.Bottom)
	}
	if mg.action.Bottom > mg.left.Bottom {
		t.Fatalf("主界面操作按钮超出左卡：bottom=%d cardBottom=%d", mg.action.Bottom, mg.left.Bottom)
	}
	if mg.preview.Bottom > mg.right.Bottom-a.s(40) {
		t.Fatalf("预览区挤到底部提示：previewBottom=%d rightBottom=%d", mg.preview.Bottom, mg.right.Bottom)
	}

	sg := a.setGeo(cr)
	if sg.remember.Bottom > sg.reset.Top {
		t.Fatalf("设置页「记住窗口大小」与底部按钮重叠：rememberBottom=%d resetTop=%d", sg.remember.Bottom, sg.reset.Top)
	}
	if sg.done.Bottom > sg.card.Bottom {
		t.Fatalf("设置页完成按钮超出卡片：doneBottom=%d cardBottom=%d", sg.done.Bottom, sg.card.Bottom)
	}
	if sg.overwrite.Bottom > sg.segTheme.Top-a.s(16) {
		t.Fatalf("设置页左栏导出区与界面区相撞：overwriteBottom=%d segThemeTop=%d", sg.overwrite.Bottom, sg.segTheme.Top)
	}
}
