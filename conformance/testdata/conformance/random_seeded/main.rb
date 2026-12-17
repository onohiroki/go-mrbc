r = Random.new(123)
p [r.rand, r.rand(10), r.rand(1..6), r.rand(3...9), r.rand(-10)]
r2 = Random.new(123)
p [r2.rand(1..6), r2.rand(1..6), r2.rand(1..6)]
r3 = Random.new(123)
p [r3.rand(6), r3.rand(100), r3.rand(4294967296)]
r4 = Random.new(7)
p [r4.rand(1.5), r4.rand(0.5), r4.rand(2.5..4.5)]
