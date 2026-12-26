package encoding

import "testing"

func BenchmarkCodecLookupParallel(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if _, err := CodecFor("json"); err != nil {
				b.Error(err)
				return
			}
		}
	})
}
