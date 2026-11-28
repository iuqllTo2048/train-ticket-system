package datastructure

import "fmt"

type Bitmap struct {
	data []uint64
	size int
}

type BitmapState struct {
	Size     int      `json:"size"`
	Free     int      `json:"free"`
	Occupied int      `json:"occupied"`
	Bits     []bool   `json:"bits"`
	Words    []string `json:"words"`
}

func NewBitmap(size int) *Bitmap {
	if size < 0 {
		panic("bitmap size cannot be negative")
	}

	wordCount := (size + 63) / 64

	return &Bitmap{
		data: make([]uint64, wordCount),
		size: size,
	}
}

func (b *Bitmap) locate(index int) (int, uint64) {
	if index < 0 || index >= b.size {
		panic("bitmap index out of range")
	}

	wordIndex := index / 64
	bitIndex := index % 64

	mask := uint64(1) << bitIndex

	return wordIndex, mask
}

// Set 将指定 bit 设置为 1。
func (b *Bitmap) Set(index int) {
	wordIndex, mask := b.locate(index)

	b.data[wordIndex] |= mask
}

// Clear 将指定 bit 设置为 0。
func (b *Bitmap) Clear(index int) {
	wordIndex, mask := b.locate(index)

	b.data[wordIndex] &^= mask
}

// Test 检查指定 bit 是否为 1。
func (b *Bitmap) Test(index int) bool {
	wordIndex, mask := b.locate(index)

	return (b.data[wordIndex] & mask) != 0
}

// Size 返回有效 bit 数量。
func (b *Bitmap) Size() int {
	return b.size
}

// FindFree 查找指定数量的空闲 bit。
// 只查询，不修改 Bitmap。
func (b *Bitmap) FindFree(count int) ([]int, bool) {
	return b.findFree(count, nil)
}

func (b *Bitmap) findFree(
	count int,
	trace *BitmapTrace,
) ([]int, bool) {

	if count <= 0 || count > b.size {
		return nil, false
	}

	result := make([]int, 0, count)

	for i := 0; i < b.size; i++ {

		if b.Test(i) {
			trace.record("occupied", i)
			continue
		}

		trace.record("found_free", i)

		result = append(result, i)

		if len(result) == count {
			return result, true
		}
	}

	return nil, false
}

// Allocate 批量分配空闲 bit。
// 只有找到足够数量的空闲 bit 才进行修改。
func (b *Bitmap) Allocate(count int) ([]int, bool) {
	return b.allocate(count, nil)
}

func (b *Bitmap) AllocateWithTrace(
	count int,
) ([]int, bool, BitmapTrace) {

	trace := BitmapTrace{
		Steps: make([]BitmapStep, 0),
	}

	indexes, ok := b.allocate(count, &trace)

	return indexes, ok, trace
}

func (b *Bitmap) allocate(
	count int,
	trace *BitmapTrace,
) ([]int, bool) {

	indexes, ok := b.findFree(count, trace)

	if !ok {
		return nil, false
	}

	for _, index := range indexes {
		b.Set(index)

		trace.record("set", index)
	}

	return indexes, true
}

// CountFree 返回空闲 bit 数量。
func (b *Bitmap) CountFree() int {
	count := 0

	for i := 0; i < b.size; i++ {
		if !b.Test(i) {
			count++
		}
	}

	return count
}

// Snapshot 返回所有有效 bit 的状态副本。
func (b *Bitmap) Snapshot() []bool {
	result := make([]bool, b.size)

	for i := 0; i < b.size; i++ {
		result[i] = b.Test(i)
	}

	return result
}

func (b *Bitmap) StateSnapshot() BitmapState {

	words := make([]string, len(b.data))

	for i, word := range b.data {
		words[i] = fmt.Sprintf("%064b", word)
	}

	free := b.CountFree()

	return BitmapState{
		Size:     b.size,
		Free:     free,
		Occupied: b.size - free,
		Bits:     b.Snapshot(),
		Words:    words,
	}
}

type BitmapStep struct {
	Operation string `json:"operation"`
	Index     int    `json:"index"`
}

type BitmapTrace struct {
	Steps     []BitmapStep `json:"steps"`
	Truncated bool         `json:"truncated"`
}

func (t *BitmapTrace) record(operation string, index int) {
	if t == nil {
		return
	}

	if len(t.Steps) >= 512 {
		t.Truncated = true
		return
	}

	t.Steps = append(t.Steps, BitmapStep{
		Operation: operation,
		Index:     index,
	})
}
