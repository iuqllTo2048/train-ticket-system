package datastructure

type Bitmap struct {
	data []uint64
	size int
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
	if count <= 0 || count > b.size {
		return nil, false
	}

	result := make([]int, 0, count)

	for i := 0; i < b.size; i++ {
		if !b.Test(i) {
			result = append(result, i)

			if len(result) == count {
				return result, true
			}
		}
	}

	return nil, false
}

// Allocate 批量分配空闲 bit。
// 只有找到足够数量的空闲 bit 才进行修改。
func (b *Bitmap) Allocate(count int) ([]int, bool) {
	indexes, ok := b.FindFree(count)

	if !ok {
		return nil, false
	}

	for _, index := range indexes {
		b.Set(index)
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
