package main

// 取消队列与确认换曲在同一把音频锁下进行，避免释放仍在播放的解码器。
func (a *player) syncSong(cancel bool) bool {
	if cancel {
		a.attempted = false
	}
	if a.nextSong == nil {
		return false
	}
	if dequeue(cancel) {
		old := a.song
		next := a.nextSong
		a.nextSong = nil
		if a.planShuffle {
			a.history = append(a.history, a.at)
			if len(a.history) > 128 {
				a.history = a.history[1:]
			}
		}
		a.adopt(a.nextIndex, 1, next)
		old.close()
		return true
	}
	if cancel {
		a.nextSong.close()
		a.nextSong = nil
	}
	return false
}
func (a *player) preload() {
	if a.attempted || a.nextSong != nil || a.song == nil || a.song.length-a.song.time() > 3 {
		return
	}
	a.attempted = true
	a.planCount = len(a.tracks)
	a.planMode = a.mode
	a.planShuffle = a.shuffle
	a.planNormalize = a.normalize
	idx, ok := a.neighbor(1, true)
	if !ok {
		return
	}
	t := a.tracks[idx]
	next := openAudio(t.path)
	if next == nil {
		return
	}
	if a.normalize && !t.indexed {
		a.assignTags(metadata(t))
	}
	if enqueue(a.song, next, a.gainFor(t)) {
		a.nextSong = next
		a.nextIndex = idx
	} else {
		next.close()
	}
}
