package score

import (
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/model/score_mirror"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store"
	"github.com/funtimecoding/soil/pkg/vulnerability/face"
	"sync"
	"time"
)

type Service struct {
	store      *store.Store
	client     face.NationalDatabase
	guard      *peer.Guard
	clock      func() time.Time
	scores     map[string]*score.Score
	state      *score_mirror.Mirror
	loaded     bool
	generation uint64
	mutex      sync.RWMutex
}
