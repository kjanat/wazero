(module
  (type (;0;) (func (param i64 i32) (result i64)))
  (type (;1;) (func (param i64 i32)))
  (func (;0;) (type 0) (param i64 i32) (result i64)
    global.get 1
    i32.eqz
    if  ;; label = @1
      unreachable
    end
    global.get 1
    i32.const 1
    i32.sub
    global.set 1
    memory.size
    global.get 0
    local.get 0
    memory.atomic.wait64
    i32.atomic.load
    local.get 0
    unreachable)
  (memory (;0;) 0 3)
  (global (;0;) (mut i64) (i64.const 2893606913523080027))
  (global (;1;) (mut i32) (i32.const 1000))
  (export "\08" (func 0))
  (export "" (memory 0))
  (export "2" (global 0)))
