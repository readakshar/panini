// Bounded candidate DP. The state adds one bit (assumption used) to place/head/compound.
// Production Decode never enters this path. Each state retains at most width paths.

package lattice

import "github.com/readakshar/panini/lexicon"

type arcPath struct {
	cost int
	from int
	via  int
	kind byte
	at   int
	head byte
	step int
}

// Proposals holds the buffers of ProposalReadings. The zero value is ready.
type Proposals struct {
	nodes   []arcPath
	Count   []int
	Steps   []int
	Piece   []byte
	Scratch []byte
}

func proposalState(at, hc, compound, used int) int {
	return ((at*Heads+hc)*2+compound)*2 + used
}

func (ps *Proposals) same(e, from, via int) bool {
	a := e
	b := from
	v := via
	for ps.nodes[a].via == v {
		if v == ViaStart {
			return true
		}
		a = ps.nodes[a].from
		v = ps.nodes[b].via
		b = ps.nodes[b].from
	}
	return false
}

func (ps *Proposals) keep(k, st int, node arcPath) {
	base := st * k
	n := ps.Count[st]
	for q := 0; q < n; q++ {
		if !ps.same(base+q, node.from, node.via) {
			continue
		}
		if ps.nodes[base+q].cost <= node.cost {
			return
		}
		for i := q; i < n-1; i++ {
			ps.nodes[base+i] = ps.nodes[base+i+1]
		}
		n--
		break
	}
	at := n
	for at > 0 && ps.nodes[base+at-1].cost > node.cost {
		at--
	}
	if at >= k {
		return
	}
	for i := min(n, k-1); i > at; i-- {
		ps.nodes[base+i] = ps.nodes[base+i-1]
	}
	ps.nodes[base+at] = node
	ps.Count[st] = min(n+1, k)
}

// Read an internal piece with the same evidence available when printed alone, without
// the word-reach shortcut. Preserve the stem reading as well as the free-standing one.
func openPiece(lx *lexicon.Lexicon, p string, vedic bool, scratch *[]byte) lexicon.Reading {
	r := lx.ReadPiece(p, vedic, scratch)
	alone := lx.ReadToken(p, vedic, scratch)
	if alone.Pada < r.Pada {
		r.Pada = alone.Pada
		r.Kind = alone.Kind
	}
	r.Nominal = min(r.Nominal, alone.Nominal)
	r.Stem = min(r.Stem, alone.Stem)
	return r
}

func (ps *Proposals) arc(lx *lexicon.Lexicon, lat *Lattice, k, at, hc, j, end int, rd lexicon.Reading, assumed bool, scores *ArcScores) {
	last := j == ViaEnd
	target := end
	nextHead := 0
	code := 0
	if !last {
		target = lat.Next[j]
		nextHead = headCode(lat.Head[j])
		code = junctionCode(lat.Flat.Rules[j], ps.Piece[len(ps.Piece)-1], lat.RightAt(j)[0])
	}
	for compound := 0; compound < 2; compound++ {
		for used := 0; used < 2; used++ {
			if assumed && used != 0 {
				continue
			}
			source := proposalState(at, hc, compound, used)
			nextUsed := used
			if assumed {
				nextUsed++
			}
			for form := 0; form < 2; form++ {
				if last && form == 1 {
					continue
				}
				own := rd.Pada
				if form == 1 {
					own = rd.Stem
				} else if compound == 1 {
					own = rd.Nominal
				}
				if own >= lexicon.NoCost {
					continue
				}
				kind := rd.Kind
				if form == 1 {
					kind = KindStem
				} else if compound == 1 {
					kind = lexicon.KindNominal
				}
				if assumed {
					kind |= Assumed
				}
				step := own + scores.At(at, target)
				if !last {
					step += lx.JunctionPrior(code, form == 1)
				}
				dest := proposalState(target, nextHead, form, nextUsed)
				n := ps.Count[source]
				for q := 0; q < n; q++ {
					e := source*k + q
					// A single assumed word is no proposal; the rest must contain a proved piece.
					if last && assumed && ps.nodes[e].via == ViaStart {
						continue
					}
					ps.keep(k, dest, arcPath{cost: ps.nodes[e].cost + step, from: e, via: j, kind: kind, at: at, head: headLetter(hc), step: step})
				}
			}
		}
	}
}

func (ps *Proposals) take(e int, rs *Readings) {
	ps.Steps = ps.Steps[:0]
	for entry := e; ps.nodes[entry].via != ViaStart; entry = ps.nodes[entry].from {
		ps.Steps = append(ps.Steps, entry)
	}
	rs.Of = append(rs.Of, rs.Count())
	rs.Cost = append(rs.Cost, ps.nodes[e].cost)
	for i := len(ps.Steps) - 1; i >= 0; i-- {
		n := ps.nodes[ps.Steps[i]]
		rs.At = append(rs.At, n.at)
		rs.Head = append(rs.Head, n.head)
		rs.Via = append(rs.Via, n.via)
		rs.Kind = append(rs.Kind, n.kind)
		rs.Step = append(rs.Step, n.step)
		rs.Entry = append(rs.Entry, -1) // not an entry in the production decoder
	}
	rs.First = append(rs.First, len(rs.At))
	rs.Distinct++
}

// ProposalReadings: allowAssumed=false is the open-internal-arcs ablation. No verifier or Parse is modified.
// At most width final paths are returned across both assumption states, before limit/band.
func ProposalReadings(lx *lexicon.Lexicon, w string, vedic bool, width, band, limit int, allowAssumed bool, scores *ArcScores, lat *Lattice, ps *Proposals, rs *Readings) bool {
	rs.Clear()
	if !mayDivide(w, vedic) {
		return false
	}
	lat.Vedic = vedic
	lat.Load(w)
	k := max(1, min(width, MaxWidth))
	states := (len(w) + 1) * Heads * 4
	ps.Count = zeroed(ps.Count, states)
	ps.nodes = resize(ps.nodes, states*k, arcPath{})
	ps.keep(k, 0, arcPath{from: -1, via: ViaStart})
	for at := 0; at < len(w); at++ {
		for hc := 0; hc < Heads; hc++ {
			base := proposalState(at, hc, 0, 0)
			if ps.Count[base]+ps.Count[base+1]+ps.Count[base+2]+ps.Count[base+3] == 0 {
				continue
			}
			for q := lat.First[at]; q < len(lat.Next)+1; q++ {
				j := ViaEnd
				if q != len(lat.Next) {
					j = lat.Order[q]
				}
				if j >= 0 && at > lat.Shared[j] {
					continue
				}
				body := w
				if j != ViaEnd {
					body = lat.LeftAt(j)
				}
				ps.Piece = ps.Piece[:0]
				if hc != 0 {
					ps.Piece = append(ps.Piece, headLetter(hc))
				}
				if at < len(body) {
					ps.Piece = append(ps.Piece, body[at:]...)
				}
				if len(ps.Piece) < 2 || len(ps.Piece) > lexicon.MaxPieceBytes {
					continue
				}
				p := string(ps.Piece)
				rd := openPiece(lx, p, vedic, &ps.Scratch)
				ps.arc(lx, lat, k, at, hc, j, len(w), rd, false, scores)
				if allowAssumed && rd.Pada == lexicon.NoCost && rd.Nominal == lexicon.NoCost && rd.Stem == lexicon.NoCost {
					hypothesis := assumedReading(p)
					ps.arc(lx, lat, k, at, hc, j, len(w), hypothesis, true, scores)
				}
			}
		}
	}
	lx.ForgetToken()
	rs.Kept = k
	rs.Bar = ChanceBase + ChancePerLetter*len(w)
	end0 := proposalState(len(w), 0, 0, 0)
	end1 := end0 + 1
	rs.Found = min(k, ps.Count[end0]+ps.Count[end1])
	a := 0
	b := 0
	for q := 0; q < rs.Found; q++ {
		first := b >= ps.Count[end1] || (a < ps.Count[end0] && ps.nodes[end0*k+a].cost <= ps.nodes[end1*k+b].cost)
		var e int
		if first {
			e = end0*k + a
			a++
		} else {
			e = end1*k + b
			b++
		}
		if q > 0 && ps.nodes[e].cost-rs.Cost[0] > band {
			break
		}
		if rs.Count() >= limit {
			break
		}
		ps.take(e, rs)
	}
	return rs.Count() > 0
}
