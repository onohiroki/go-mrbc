m = "hello" =~ /(h)(e)/
p m
p $1
p $2
p $&
p $`
p $'
p $~ && $~[0]
p defined?($~)

match = /(?<word>[a-z]+)/.match("abc123")
p match[:word]
p match.begin(0)
p match.end(0)
p match.captures
p "a1b2".scan(/\d/)
p "abc".sub(/b/, "B")
p "abc".gsub(/[ab]/, "X")
p "abc".match?(/b/)
p "abc".split(/b/)
p :abc.match?(/b/)
p Regexp.escape("a.b")
