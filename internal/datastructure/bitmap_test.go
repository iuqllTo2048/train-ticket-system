package datastructure

import "testing"

func TestBitmapBasic(t *testing.T) {
	b := NewBitmap(130)

	indexes := []int{0, 63, 64, 69, 127, 128, 129}

	// 标记占用
	for _, index := range indexes {
		b.Set(index)
	}

	// 验证全部 130 个 bit 的状态
	for i := 0; i < b.Size(); i++ {
		expected := false

		for _, index := range indexes {
			if i == index {
				expected = true
				break
			}
		}

		if b.Test(i) != expected {
			t.Fatalf("bit %d 状态错误", i)
		}
	}

	t.Logf("占用后的底层数据：%064b", b.data)

	// 释放部分座位
	b.Clear(63)
	b.Clear(64)
	b.Clear(129)

	if b.Test(63) || b.Test(64) || b.Test(129) {
		t.Fatal("释放失败")
	}

	if !b.Test(0) || !b.Test(69) ||
		!b.Test(127) || !b.Test(128) {
		t.Fatal("释放操作影响了其他座位")
	}

	t.Logf("释放后的底层数据：%064b", b.data)

	t.Log("Bitmap 基础操作与跨64位边界测试通过")
}

func TestBitmapAllocate(t *testing.T) {
	b := NewBitmap(66)

	// 提前占用前63个座位。
	for i := 0; i < 63; i++ {
		b.Set(i)
	}

	// 剩余下标：63、64、65。
	indexes, ok := b.Allocate(2)

	if !ok || len(indexes) != 2 {
		t.Fatal("座位分配失败")
	}

	if indexes[0] != 63 || indexes[1] != 64 {
		t.Fatalf("分配结果错误：%v", indexes)
	}

	t.Logf("第一次分配下标：%v", indexes)

	if b.CountFree() != 1 {
		t.Fatal("空闲座位数量错误")
	}

	// 只剩1个座位，却尝试购买2张票。
	_, ok = b.Allocate(2)

	if ok {
		t.Fatal("余票不足时不应该分配成功")
	}

	if b.Test(65) || b.CountFree() != 1 {
		t.Fatal("分配失败却修改了Bitmap")
	}

	t.Log("余票不足时，Bitmap保持不变")

	// 释放下标63，再次分配。
	b.Clear(63)

	indexes, ok = b.Allocate(2)

	if !ok || len(indexes) != 2 ||
		indexes[0] != 63 || indexes[1] != 65 {
		t.Fatalf("释放后的重新分配错误：%v", indexes)
	}

	t.Logf("第二次分配下标：%v", indexes)

	if b.CountFree() != 0 {
		t.Fatal("Bitmap应该已经全部占用")
	}

	// 验证 Snapshot 是独立副本。
	snapshot := b.Snapshot()
	snapshot[0] = false

	if !b.Test(0) {
		t.Fatal("修改Snapshot影响了原始Bitmap")
	}

	t.Log("Bitmap批量分配、释放及快照测试通过")
}
