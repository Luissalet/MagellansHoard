package main

import "fmt"

// Fields protected by the fleet mutex. Viewers never take the worker lock,
// refresh its expiry or receive a control session ID.
type liveView struct {
	code    string
	current sample
	testing bool
}

func (f *fleet) live(r Request) (M, error) {
	f.Lock()
	defer f.Unlock()
	if r.Session != "" {
		for _, v := range f.sessions {
			if v.personal || v.view.code != r.Session {
				continue
			}
			frame := v.view.current
			m := M{"sample": frame, "testing": v.view.testing}
			if r.Index == frame.Index {
				m["unchanged"] = true
			} else {
				m["image"] = frame.shot
				m["image_sha256"] = frame.SHA
			}
			return m, nil
		}
	}
	return nil, fmt.Errorf("vista no disponible o revocada")
}
func (f *fleet) shareView(v *voyage, op string) (M, error) {
	f.Lock()
	defer f.Unlock()
	if op == "unshare_view" {
		v.view = liveView{}
		return M{"sharing_view": false}, nil
	}
	if v.personal || v.manual.Load() || !v.log.on || len(v.log.frames) == 0 {
		return nil, fmt.Errorf("inicia el historial de la pestaña pública")
	}
	last := v.log.frames[len(v.log.frames)-1]
	if last.Index <= v.viewStart {
		return nil, fmt.Errorf("espera a una captura de esta grabación")
	}
	v.view = liveView{code: randomID(), current: last, testing: v.testing}
	return M{"sharing_view": true, "code": v.view.code, "sample": last, "testing": v.testing}, nil
}

func (f *fleet) updateView(v *voyage, result M) {
	f.Lock()
	defer f.Unlock()
	if v.view.code != "" {
		if len(v.log.frames) > 0 {
			v.view.current = v.log.frames[len(v.log.frames)-1]
		}
		v.view.testing = v.testing
		result["sharing_view"] = true
	}
}
