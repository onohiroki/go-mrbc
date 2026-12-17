@iv = "IV"
$gv = "GV"
p "a#@iv" + "b"
p "x#$gv" + "y"
p "#@iv#$gv"
p :"s#@iv"

cls = Class.new do
  @@cv = "CV"
  def self.read; "c#@@cv"; end
end
p cls.read
@n = 42
@u = nil
p "#@n"
p "#@u"
p "# x"
p "#@ ".length

result = case "hello"
         in "hello" then :literal
         end
p result
expected = "lo"
result = case "hello"
         in "hel#{expected}" then :interp
         else :no
         end
p result
result = case "ab"
         in "ab" | "cd" then :alt
         else :no
         end
p result
p((1 in 1))
p((1 in 2))
