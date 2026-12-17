p defined?(1)
p defined?("s")
p defined?(:sym)
p defined?([1, 2])
p defined?({a: 1})
p defined?(nil)
p defined?(true)
p defined?(false)
p defined?(1..2)
p defined?(defined?(x))
p defined?(self)
lv = 1
p defined?(lv)
p defined?(unset = 1)
p defined?(unset)
n = 5
p defined?(n += 100)
p n

DEFINED_CONST = 1
module DefinedMod
  Inner = 2
end
class DefinedBase
  Sub = 3
end
class DefinedChild < DefinedBase
end

o = Object.new
o.instance_eval { @iv = 1 }
p defined?(@iv)
p o.instance_eval { defined?(@iv) }
p o.instance_eval { defined?(@missing) }
p defined?(DEFINED_CONST)
p defined?(Object)
p defined?(NoSuchConstant)
p defined?(DefinedMod::Inner)
p defined?(DefinedMod::Missing)
p defined?(DefinedChild::Sub)
p defined?(Float::INFINITY)
p defined?(puts)
p defined?(no_such_method_at_all)
evaluated = false
defined?(no_such_method_at_all(evaluated = true))
p evaluated

$defined_gvar = 1
p defined?($defined_gvar)
p defined?($no_such_global)

cls = Class.new do
  @@cv = 1
  def present; defined?(@@cv); end
  def absent; defined?(@@missing); end
end
obj = cls.new
p obj.present
p obj.absent

def defined_with_block
  defined?(yield)
end
p defined_with_block {}
p defined_with_block

base = Class.new { def greet; end }
derived = Class.new(base) { def greet; defined?(super); end }
p derived.new.greet
standalone = Class.new { def solo; defined?(super); end }
p standalone.new.solo
