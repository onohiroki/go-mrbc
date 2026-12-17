p [1, 2].map { it * 2 }
p [1, 2, 3].select { it.odd? }
p proc { it }.parameters
p -> { it }.parameters
p [1].map { tmp = it; tmp + 1 }
p [[1, 2]].map { [it, 9] }
