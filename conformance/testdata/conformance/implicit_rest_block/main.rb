p proc { |a,| a }.call([1, 2, 3])
[[1, 2, 3]].each { |a,| p a }
p proc { |a, b,| [a, b] }.call([1, 2, 3])
p proc { |a,| a }.call(7)
p ->(a, b) { [a, b] }.call(1, 2)
