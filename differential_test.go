package learning_test

// Exhaustive day-by-day regression coverage for the three schedules whose
// cycle math was converted from "walk forward from the epoch" to closed-form
// arithmetic (929, Yerushalmi and Tanakh Yomi).
//
// Every day in the supported range is evaluated and folded into an FNV-1a
// checksum, one block at a time so a failure points at a date range. The
// expected checksums were generated from the original implementation, before
// the optimization, so any change in output for any single day in ~200 years
// will fail here.
//
// The one deliberate exception is documented on the Vilna table.

import (
	"strconv"
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
	"github.com/hebcal/learning/dafyomi"
	"github.com/hebcal/learning/nine29"
	"github.com/hebcal/learning/tanakhyomi"
	"github.com/hebcal/learning/yerushalmi"
	"github.com/stretchr/testify/assert"
)

// fnv1a is the 32-bit FNV-1a hash of s.
func fnv1a(s string) uint32 {
	var h uint32 = 0x811c9dc5
	for i := 0; i < len(s); i++ {
		h ^= uint32(s[i])
		h *= 0x01000193
	}
	return h
}

// block is an inclusive [startAbs, endAbs] range of R.D. days, the number of
// days it contains, and the expected checksum.
type block struct {
	startAbs, endAbs greg.RD
	numDays          int
	checksum         uint32
}

func checkBlocks(t *testing.T, blocks []block, serialize func(abs greg.RD) string) {
	t.Helper()
	assert := assert.New(t)
	for _, b := range blocks {
		var sb []byte
		n := 0
		for abs := b.startAbs; abs <= b.endAbs; abs++ {
			sb = strconv.AppendInt(sb, int64(abs), 10)
			sb = append(sb, '\t')
			sb = append(sb, serialize(abs)...)
			sb = append(sb, '\n')
			n++
		}
		actual := fnv1a(string(sb))
		// Include the range in the failure message rather than asserting bare numbers
		assert.Equal(
			[]string{strconv.FormatInt(int64(b.startAbs), 10), strconv.FormatInt(int64(b.endAbs), 10),
				strconv.Itoa(b.numDays), strconv.FormatUint(uint64(b.checksum), 16)},
			[]string{strconv.FormatInt(int64(b.startAbs), 10), strconv.FormatInt(int64(b.endAbs), 10),
				strconv.Itoa(n), strconv.FormatUint(uint64(actual), 16)},
		)
	}
}

func serialize929(abs greg.RD) string {
	r, ok := nine29.New(hdate.MustFromRD(abs))
	if !ok {
		return "null"
	}
	return strconv.Itoa(r.CycleNum) + "|" + strconv.Itoa(r.CycleChap) + "|" +
		r.Book + "|" + strconv.Itoa(r.BookChap)
}

func serializeYerushalmi(ed yerushalmi.Edition, name string) func(abs greg.RD) string {
	return func(abs greg.RD) string {
		d, err := yerushalmi.New(hdate.MustFromRD(abs), ed)
		if err != nil || d.Blatt == 0 {
			return "null"
		}
		return name + "|" + d.Name + "|" + strconv.Itoa(d.Blatt)
	}
}

func serializeTanakhYomi(abs greg.RD) string {
	r, ok := tanakhyomi.New(hdate.MustFromRD(abs))
	if !ok {
		return "null"
	}
	return r.Name + "|" + r.Blatt + "|" + r.Verses
}

func TestDifferential929(t *testing.T) {
	blocks := []block{
		{735588, 744364, 8777, 0xf892e9a3},
		{744365, 753495, 9131, 0xf1ca53cf},
		{753496, 762627, 9132, 0x9023d295},
		{762628, 771757, 9130, 0xb549556e},
		{771758, 780888, 9131, 0xb42e598f},
		{780889, 790019, 9131, 0xd46b8808},
		{790020, 799151, 9132, 0xcf2564b8},
		{799152, 803533, 4382, 0xafbc6327},
	}
	assert.Equal(t, nine29.Nine29Start, blocks[0].startAbs)
	checkBlocks(t, blocks, serialize929)
}

func TestDifferentialYerushalmiSchottenstein(t *testing.T) {
	blocks := []block{
		{738473, 747286, 8814, 0x3a69294b},
		{747287, 756417, 9131, 0x716f3c7e},
		{756418, 765549, 9132, 0xc580a991},
		{765550, 774679, 9130, 0x12a933a1},
		{774680, 783810, 9131, 0x4b82d25d},
		{783811, 792941, 9131, 0x5fd5e81f},
		{792942, 802073, 9132, 0xf8dc0ec1},
		{802074, 803533, 1460, 0x2c239f6b},
	}
	assert.Equal(t, yerushalmi.SchottensteinStartRD, blocks[0].startAbs)
	checkBlocks(t, blocks, serializeYerushalmi(yerushalmi.Schottenstein, "schottenstein"))
}

// TestDifferentialTanakhYomi was regenerated when the Masoretic table gained
// the second-book half of the 12 sedarim that cross a book boundary (and
// colons in the Joshua 4.1/4.2 split). With those 14 verse strings mapped
// back to their old values, every block reproduced the previous checksum, so
// the cycle itself is unchanged.
func TestDifferentialTanakhYomi(t *testing.T) {
	blocks := []block{
		{711426, 720258, 8833, 0xfca01a97},
		{720259, 729389, 9131, 0xa3fa16d2},
		{729390, 738520, 9131, 0x1fbea38e},
		{738521, 747651, 9131, 0xb772adf5},
		{747652, 756783, 9132, 0xff02b225},
		{756784, 765914, 9131, 0x89e491b4},
		{765915, 775044, 9130, 0x8b426ca0},
		{775045, 784175, 9131, 0x27c8d86e},
		{784176, 793307, 9132, 0x7d8dc4d3},
		{793308, 802438, 9131, 0xd71339ec},
		{802439, 803533, 1095, 0x5f47fbf4},
	}
	assert.Equal(t, tanakhyomi.TanakhYomiStart, blocks[0].startAbs)
	checkBlocks(t, blocks, serializeTanakhYomi)
}

// TestDifferentialYerushalmiVilna is byte-for-byte identical to the
// pre-optimization implementation for the 70,315 days from 1980-02-02 up to
// the cycle rollover on 2172-08-08.
func TestDifferentialYerushalmiVilna(t *testing.T) {
	blocks := []block{
		{722847, 731977, 9131, 0xd972b71a},
		{731978, 741108, 9131, 0xd05f841f},
		{741109, 750239, 9131, 0x12e406fd},
		{750240, 759370, 9131, 0x80fa6c91},
		{759371, 768501, 9131, 0xbb2c2e13},
		{768502, 777632, 9131, 0x8f98a83d},
		{777633, 786763, 9131, 0xdc4f88c9},
		{786764, 793161, 6398, 0xf019973c},
	}
	assert.Equal(t, yerushalmi.VilnaStartRD, blocks[0].startAbs)
	checkBlocks(t, blocks, serializeYerushalmi(yerushalmi.Vilna, "vilna"))
}

// TestDifferentialYerushalmiVilnaAfterRollover covers the range past
// 2172-08-08, where the original implementation panicked with "this code
// should be unreachable" and was thereafter permanently one daf behind, so
// these checksums intentionally differ from the original.
func TestDifferentialYerushalmiVilnaAfterRollover(t *testing.T) {
	blocks := []block{
		{793162, 802292, 9131, 0x5e59804d},
		{802293, 803533, 1241, 0xf9e75eac},
	}
	checkBlocks(t, blocks, serializeYerushalmi(yerushalmi.Vilna, "vilna"))
}

// TestFarFutureYearIsComputable exercises a date roughly a millennium out,
// which the walk-forward implementations resolved only after grinding through
// every intervening cycle.
func TestFarFutureYearIsComputable(t *testing.T) {
	assert := assert.New(t)
	hd := hdate.MustFromGregorian(2999, time.June, 15)

	daf, err := dafyomi.New(hd)
	assert.NoError(err)
	assert.NotEmpty(daf.Name)
	if r, ok := nine29.New(hd); ok {
		assert.Greater(r.CycleChap, 0)
	}
	schott, err := yerushalmi.New(hd, yerushalmi.Schottenstein)
	assert.NoError(err)
	assert.NotEqual(0, schott.Blatt)
	vilna, err := yerushalmi.New(hd, yerushalmi.Vilna)
	assert.NoError(err)
	assert.NotEmpty(vilna.Name)
	if r, ok := tanakhyomi.New(hd); ok {
		assert.NotEmpty(r.Blatt)
	}
}
