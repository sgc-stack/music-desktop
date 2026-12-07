//package services
//
//import (
//	"context"
//	"fmt"
//	"log"
//	"sync"
//	"time"
//
//	"github.com/gen2brain/go-mpv"
//	"github.com/wailsapp/wails/v3/pkg/application"
//)
//
//const (
//	_         = iota
//	udTimePos = iota
//	udDuration
//	udPause
//)
//
//type PlayerService struct {
//	app *application.App
//	mpv *mpv.Mpv
//	mu  sync.Mutex
//}
//
//func NewPlayerService(app *application.App) *PlayerService {
//	m := mpv.New()
//
//	_ = m.SetPropertyString("audio-display", "no")
//	// 也可以同时禁用视频输出兜底
//	_ = m.SetPropertyString("video", "no")
//	// 新版需要 Initialize
//	if err := m.Initialize(); err != nil {
//		log.Fatalf("mpv Initialize failed: %v", err)
//	}
//
//	apiVer := m.APIVersion()
//	mpvVer := m.GetPropertyString("mpv-version")
//	log.Println("mpv API:", apiVer, "version:", mpvVer)
//
//	//if err := m.ObserveProperty(udTimePos, "time-pos", mpv.FormatDouble); err != nil {
//	//	log.Fatal(err)
//	//}
//	if err := m.ObserveProperty(udDuration, "duration", mpv.FormatDouble); err != nil {
//		log.Fatal(err)
//	}
//	if err := m.ObserveProperty(udPause, "pause", mpv.FormatFlag); err != nil {
//		log.Fatal(err)
//	}
//
//	s := &PlayerService{app: app, mpv: m}
//	go s.eventLoop()
//	return s
//}
//
//func (s *PlayerService) eventLoop() {
//	for {
//		ev := s.mpv.WaitEvent(0)
//		if ev == nil {
//			time.Sleep(50 * time.Millisecond)
//			continue
//		}
//
//		if ev.Error != nil {
//			log.Println("mpv event error:", ev.Error)
//			s.app.Event.Emit("player:error", ev.Error.Error())
//			continue
//		}
//
//		switch ev.EventID {
//		case mpv.EventPropertyChange:
//			prop := ev.Property()
//			switch ev.ReplyUserdata {
//			//case udTimePos:
//			//	s.app.Event.Emit("player:time-pos", prop.Data)
//			case udDuration:
//				s.app.Event.Emit("player:duration", prop.Data)
//			case udPause:
//				s.app.Event.Emit("player:pause", prop.Data)
//			}
//		case mpv.EventEnd:
//			ef := ev.EndFile()
//			s.mu.Lock()
//			detail := s.mpv.GetPropertyString("error")
//			s.mu.Unlock()
//
//			log.Printf("mpv end-file reason=%s, endFileErr=%v, mpv error prop=%s",
//				ef.Reason.String(), ef.Error, detail)
//
//			// 判定加载失败
//			if ef.Reason == 0 {
//				log.Println("✅ 正常播放完毕")
//				s.app.Event.Emit("player:finished", detail)
//			} else if ef.Reason == 4 {
//				log.Printf("will emit player:load-error, detail=%q", detail)
//				s.app.Event.Emit("player:load-error", detail)
//			}
//
//			s.app.Event.Emit("player:ended", map[string]any{
//				"reason": ef.Reason.String(),
//				"detail": detail,
//			})
//		}
//	}
//}
//
//func (s *PlayerService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
//	go s.startTimePoller()
//	return nil
//}
//
//func (s *PlayerService) startTimePoller() {
//	ticker := time.NewTicker(50 * time.Millisecond)
//	defer ticker.Stop()
//	lastPos := 0.0
//	stalledCount := 0
//	for range ticker.C {
//		s.mu.Lock()
//		val, err := s.mpv.GetProperty("audio-pts/full", mpv.FormatDouble)
//		// 同时读一下时长，用于判断是否接近结尾
//		durVal, _ := s.mpv.GetProperty("duration", mpv.FormatDouble)
//		s.mu.Unlock()
//
//		if err != nil {
//
//			continue
//		}
//		pos, ok := val.(float64)
//		if !ok {
//
//			continue
//		}
//
//		duration, _ := durVal.(float64)
//
//		// 如果 pos 有效且大于 0，正常推送
//		if pos > 0 {
//			if pos > lastPos {
//				lastPos = pos
//				stalledCount = 0
//			} else {
//				stalledCount++
//			}
//			s.app.Event.Emit("player:time-pos", pos)
//
//		} else {
//			stalledCount++
//		}
//
//		// 关键修正：如果音频位置停滞，且已经非常接近总时长，推送最终时间
//		if stalledCount > 2 && duration > 0 && lastPos > duration-1.5 {
//			// 用总时长作为最终推送值，让歌词走完
//			s.app.Event.Emit("player:time-pos", duration)
//			// 可选：这里也可以触发一个“播放即将结束”的事件给前端
//		}
//	}
//}
//
//func (s *PlayerService) Play(url string) error {
//	s.mu.Lock()
//	defer s.mu.Unlock()
//	fmt.Printf("播放音乐地址：%s", url)
//	err := s.mpv.CommandString("loadfile " + url + " replace")
//	if err != nil {
//		return err
//	}
//	s.app.Event.Emit("player:status", true)
//	return nil
//}
//
//func (s *PlayerService) Pause() error {
//	err := s.mpv.SetPropertyString("pause", "yes")
//	if err != nil {
//		return err
//	}
//	s.app.Event.Emit("player:status", false)
//	return nil
//}
//
//func (s *PlayerService) Resume() error {
//	err := s.mpv.SetPropertyString("pause", "no")
//	if err != nil {
//		return err
//	}
//	s.app.Event.Emit("player:status", true)
//	return nil
//}
//
//func (s *PlayerService) Toggle() error {
//	val := s.mpv.GetPropertyString("pause")
//	if val == "yes" {
//		return s.Resume()
//	}
//	return s.Pause()
//}
//
//func (s *PlayerService) Seek(sec float64) error {
//	return s.mpv.CommandString(fmt.Sprintf("seek %f absolute", sec))
//}
//
//func (s *PlayerService) SetVolume(v int) error {
//	return s.mpv.SetPropertyString("volume", fmt.Sprintf("%d", v))
//}
//
//func (s *PlayerService) Stop() error {
//	return s.mpv.CommandString("stop")
//}
//
//func (s *PlayerService) Close() {
//	_ = s.mpv.UnobserveProperty(udTimePos)
//	_ = s.mpv.UnobserveProperty(udDuration)
//	_ = s.mpv.UnobserveProperty(udPause)
//	s.mpv.Destroy()
//}

package services

import (
	"fmt"
	"log"
	"sync"

	"github.com/gen2brain/go-mpv"
	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	udTimePos = iota
	udDuration
	udPause
)

type PlayerService struct {
	app *application.App
	mpv *mpv.Mpv
	mu  sync.Mutex
}

func NewPlayerService(app *application.App) *PlayerService {
	m := mpv.New()

	_ = m.SetPropertyString("audio-display", "no")
	_ = m.SetPropertyString("video", "no")

	if err := m.Initialize(); err != nil {
		log.Fatalf("mpv Initialize failed: %v", err)
	}

	// 🌟 核心修复 1：直接监听 time-pos 事件，抛弃轮询！
	if err := m.ObserveProperty(udTimePos, "time-pos", mpv.FormatDouble); err != nil {
		log.Fatal(err)
	}
	if err := m.ObserveProperty(udDuration, "duration", mpv.FormatDouble); err != nil {
		log.Fatal(err)
	}
	if err := m.ObserveProperty(udPause, "pause", mpv.FormatFlag); err != nil {
		log.Fatal(err)
	}

	s := &PlayerService{app: app, mpv: m}
	go s.eventLoop()
	return s
}

func (s *PlayerService) eventLoop() {
	for {
		// 🌟 核心修复 2：传入 -1 (或者一个超时时间比如 100)
		// 取决于 go-mpv 库的实现，通常传负数或 0 代表阻塞，如果有超时机制最好设为 100ms 超时
		// 如果库不支持超时，就一直阻塞，无需 Sleep
		ev := s.mpv.WaitEvent(-1)
		if ev == nil {
			continue
		}

		if ev.Error != nil {
			log.Println("mpv event error:", ev.Error)
			continue
		}

		switch ev.EventID {
		case mpv.EventPropertyChange:
			prop := ev.Property()
			switch ev.ReplyUserdata {
			case udTimePos:
				// 🌟 核心修复 3：直接把 mpv 推送的时间发给前端
				s.app.Event.Emit("player:time-pos", prop.Data)
			case udDuration:
				s.app.Event.Emit("player:duration", prop.Data)
			case udPause:
				s.app.Event.Emit("player:pause", prop.Data)
			default:
				fmt.Printf("unhandled default case")
			}
		case mpv.EventEnd:
			ef := ev.EndFile()
			log.Printf("mpv end-file reason=%s, endFileErr=%v", ef.Reason.String(), ef.Error)

			if ef.Reason == 0 {
				log.Println("✅ 正常播放完毕")
				// 🌟 核心修复 4：结束时手动归零一次进度
				s.app.Event.Emit("player:time-pos", 0.0)
				s.app.Event.Emit("player:finished", "")
			} else if ef.Reason == 4 {
				s.app.Event.Emit("player:load-error", "加载失败")
			}
		}
	}
}

// 🌟 彻底删除 startTimePoller 协程和 ServiceStartup

func (s *PlayerService) Play(url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Printf("播放音乐地址：%s\n", url)
	err := s.mpv.CommandString("loadfile " + url + " replace")
	if err != nil {
		return err
	}
	s.app.Event.Emit("player:status", true)
	return nil
}

func (s *PlayerService) Pause() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.mpv.SetPropertyString("pause", "yes")
	if err != nil {
		return err
	}
	s.app.Event.Emit("player:status", false)
	return nil
}

func (s *PlayerService) Resume() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := s.mpv.SetPropertyString("pause", "no")
	if err != nil {
		return err
	}
	s.app.Event.Emit("player:status", true)
	return nil
}

func (s *PlayerService) Toggle() error {
	val := s.mpv.GetPropertyString("pause")
	if val == "yes" {
		return s.Resume()
	}
	return s.Pause()
}

func (s *PlayerService) Seek(sec float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mpv.CommandString(fmt.Sprintf("seek %f absolute", sec))
}

func (s *PlayerService) SetVolume(v int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mpv.SetPropertyString("volume", fmt.Sprintf("%d", v))
}

func (s *PlayerService) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mpv.CommandString("stop")
}

func (s *PlayerService) Close() {
	_ = s.mpv.UnobserveProperty(udTimePos)
	_ = s.mpv.UnobserveProperty(udDuration)
	_ = s.mpv.UnobserveProperty(udPause)
	s.mpv.Destroy()
}
