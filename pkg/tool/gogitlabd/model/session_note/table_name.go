package session_note

import "github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"

func (Note) TableName() string {
	return constant.SessionNoteTable
}
