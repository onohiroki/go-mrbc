class Acc
  attr_accessor :x
  def initialize(x); @x = x; end
end

a = Acc.new(10)
p(a.x += 5)
p a.x
b = Acc.new(nil)
p(b.x ||= 7)
p b.x
c = Acc.new(3)
p(c.x &&= 9)
p c.x

calls = 0
get = -> { calls += 1; Acc.new(1) }
p(get.call.x += 2)
p calls

evaluated = false
nil&.x += (evaluated = true; 5)
p evaluated
nil&.x ||= (evaluated = true; 5)
p evaluated
nil&.x &&= (evaluated = true; 5)
p evaluated

d = Acc.new(10)
p(d&.x += 5)
p d.x
e_ = Acc.new(nil)
p(e_&.x ||= 7)
p e_.x
f = Acc.new(3)
p(f&.x &&= 9)
p f.x
