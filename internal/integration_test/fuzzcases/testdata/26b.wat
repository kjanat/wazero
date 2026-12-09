(module
  (type (;0;) (func (param i64 i32)))
  (func (;0;) (type 0) (param i64 i32)
    global.get 0
    i32.eqz
    if  ;; label = @1
      unreachable
    end
    global.get 0
    i32.const 1
    i32.sub
    global.set 0
    i32.const -1073741824
    local.get 0
    local.get 0
    memory.atomic.wait64
    i32.load16_u
    drop)
  (memory (;0;) 0 0)
  (global (;0;) (mut i32) (i32.const 1000))
  (export "\000" (func 0))
  (export "" (memory 0)))
