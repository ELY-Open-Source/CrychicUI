package devtools

import "fmt"

// network places a service map's services by column and row.
type network struct {
	services   []Service
	calls      []Call
	index      map[string]int
	layer, pos []int
	cols, most int
}

// newNetwork checks the services and calls and places them.
func newNetwork(title string, services []Service, calls []Call) network {
	v := network{services: services, calls: calls, index: map[string]int{}, pos: make([]int, len(services))}
	for i, n := range services {
		validHealth("ServiceMap", n.Name, n.State)
		v.index[n.Name] = i
	}
	unique("ServiceMap", column(services, func(n Service) string { return n.Name }))
	for _, k := range calls {
		_, a := v.index[k.From]
		_, b := v.index[k.To]
		if !a || !b || k.From == k.To {
			panic(fmt.Sprintf("devtools: ServiceMap call %q to %q needs two known services", k.From, k.To))
		}
	}
	unique("ServiceMap calls", column(calls, Call.key))
	v.layer = layers(title, len(services), calls, v.index)
	rows := map[int]int{}
	for i, l := range v.layer {
		v.pos[i] = rows[l]
		rows[l]++
		v.cols, v.most = max(v.cols, l+1), max(v.most, rows[l])
	}
	return v
}

// spot is the column and row of a named service.
func (v network) spot(name string) (col, row int) {
	i, ok := v.index[name]
	if !ok {
		return 0, 0 // a service on its way out
	}
	return v.layer[i], v.pos[i]
}

// plan is a map's sizes at one width.
type plan struct {
	w, h, nodeW, nodeH, unit float32
	cols                     int
}

// plan fits the columns to seen, in units of space.
func (v network) plan(seen, unit float32) plan {
	pad, gaps, cols := 3*unit, float32(v.cols-1)*6*unit, float32(v.cols)
	g := plan{w: max(seen, 2*pad+cols*18*unit+gaps), nodeH: 10 * unit, unit: unit, cols: v.cols}
	g.nodeW = min(32*unit, (g.w-2*pad-gaps)/cols)
	g.h = 2*pad + float32(v.most)*g.nodeH + float32(v.most-1)*3*unit
	return g
}

// at is the node's corner at col and row.
func (g plan) at(col, row int) (x, y float32) {
	pad := 3 * g.unit
	x = (g.w - g.nodeW) / 2
	if g.cols > 1 {
		x = pad + float32(col)*(g.w-2*pad-g.nodeW)/float32(g.cols-1)
	}
	return x, pad + float32(row)*(g.nodeH+3*g.unit)
}

// layers is each service's depth along calls; loops panic.
func layers(title string, n int, calls []Call, index map[string]int) []int {
	out := make([][]int, n)
	in := make([]int, n)
	for _, k := range calls {
		a, b := index[k.From], index[k.To]
		out[a] = append(out[a], b)
		in[b]++
	}
	depth := make([]int, n)
	var queue []int
	for i := range n {
		if in[i] == 0 {
			queue = append(queue, i)
		}
	}
	done := 0
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		done++
		for _, j := range out[i] {
			depth[j] = max(depth[j], depth[i]+1)
			if in[j]--; in[j] == 0 {
				queue = append(queue, j)
			}
		}
	}
	if done < n {
		panic(fmt.Sprintf("devtools: ServiceMap %q calls form a loop", title))
	}
	return depth
}
