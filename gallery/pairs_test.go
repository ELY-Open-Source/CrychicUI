package gallery

import (
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
)

const (
	pairsLimit = 224 // MyGo's; more pairs silently show light
	pairsNear  = 200
	pairsEnv   = "CRYCHIC_PAIRS"
)

var pairsLine = regexp.MustCompile(`(?m)^pairs (\d+) entries (\d+)`)

// usedPairs counts this process's LightDark pairs, using up the rest.
func usedPairs() int {
	left := 0
	for left <= pairsLimit && s.LightDark(s.RGB(1, 254, uint8(left)), s.RGB(254, 1, uint8(left))).Themed() {
		left++
	}
	return pairsLimit - left
}

// countPairs counts in another process, as counting spends them.
func countPairs(t *testing.T, what string) (pairs, shown int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestLightDarkPairs$", "-test.v", "-test.timeout=60m")
	cmd.Env = append(os.Environ(), pairsEnv+"="+what)
	out, err := cmd.CombinedOutput()
	m := pairsLine.FindSubmatch(out)
	if err != nil || m == nil {
		t.Fatalf("counting %q: %v\n%s", what, err, out)
	}
	pairs, _ = strconv.Atoi(string(m[1]))
	shown, _ = strconv.Atoi(string(m[2]))
	return pairs, shown
}

func TestLightDarkPairs(t *testing.T) {
	switch v, child := os.LookupEnv(pairsEnv); {
	case child && v == "gallery":
		opened := 0
		for _, e := range Entries() {
			t.Run(e.Name, func(t *testing.T) {
				if a, _ := open(t, e.Path()); a.Snapshot().Shown == e.Path() {
					opened++
				}
			})
		}
		open(t, "/")
		fmt.Printf("\npairs %d entries %d\n", usedPairs(), opened)
		return
	case child:
		n, err := strconv.Atoi(v)
		if err != nil {
			t.Fatal(err)
		}
		for i := range n {
			s.LightDark(s.RGB(2, 253, uint8(i)), s.RGB(253, 2, uint8(i)))
		}
		fmt.Printf("\npairs %d entries 0\n", usedPairs())
		return
	}
	base, _ := countPairs(t, "0")
	if got, _ := countPairs(t, "30"); got != base+30 {
		t.Errorf("30 more pairs count as %d over %d", got, base)
	}
	if got, _ := countPairs(t, strconv.Itoa(pairsNear)); got < pairsNear {
		t.Errorf("%d pairs count as %d", pairsNear, got)
	}
	got, shown := countPairs(t, "gallery")
	if got >= pairsNear {
		t.Errorf("the gallery makes %d LightDark pairs, near MyGo's limit of %d", got, pairsLimit)
	}
	if shown != len(Entries()) {
		t.Errorf("counted over %d entries, want %d", shown, len(Entries()))
	}
	t.Logf("%d pairs over %d entries", got, shown)
}
