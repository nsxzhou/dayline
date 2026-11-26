package model

import (
	"errors"
	"testing"
	"time"
)

func validAttachment() Attachment {
	return Attachment{
		ID:           "0193a0f0-0000-7000-8000-000000000001",
		EntryID:      "0193a0f0-0000-7000-8000-000000000002",
		Kind:         KindImage,
		RelPath:      "attachments/2026/11/0193a0f0_shot.png",
		OriginalName: "shot.png",
		MIME:         "image/png",
		SizeBytes:    1024,
		CreatedAt:    time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC),
	}
}

func TestAttachmentValidate(t *testing.T) {
	a := validAttachment()
	if err := a.Validate(); err != nil {
		t.Fatalf("合法附件被拒: %v", err)
	}
	if !a.IsImage() {
		t.Error("image 类型未被识别")
	}

	cases := map[string]func(*Attachment){
		"缺 id":       func(a *Attachment) { a.ID = "" },
		"缺 entry id": func(a *Attachment) { a.EntryID = "" },
		"类型无效":       func(a *Attachment) { a.Kind = "audio" },
		"缺原文件名":      func(a *Attachment) { a.OriginalName = "" },
		"缺 MIME":     func(a *Attachment) { a.MIME = "" },
		"大小为负":       func(a *Attachment) { a.SizeBytes = -1 },
		"缺时间":        func(a *Attachment) { a.CreatedAt = time.Time{} },
		"绝对路径":       func(a *Attachment) { a.RelPath = "/etc/passwd" },
		"越出库目录":      func(a *Attachment) { a.RelPath = "attachments/../../x.png" },
		"空路径":        func(a *Attachment) { a.RelPath = "" },
	}
	for name, breakIt := range cases {
		a := validAttachment()
		breakIt(&a)
		if err := a.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: 应当被拒绝，得到 %v", name, err)
		}
	}
}

func TestAttachmentKind(t *testing.T) {
	if !KindFile.Valid() || Kind("audio").Valid() {
		t.Error("Kind.Valid 判断错误")
	}
}
