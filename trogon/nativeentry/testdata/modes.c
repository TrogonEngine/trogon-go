// Independent fixture only. No C code is compiled into the Go runtime.
#include <stdint.h>
typedef void (*draw4)(void*, uint32_t,uint32_t,uint32_t,uint32_t);
typedef void (*draw5)(void*, uint32_t,uint32_t,uint32_t,int32_t,uint32_t);
uint64_t counter;
void leaf4(void *h, uint32_t a,uint32_t b,uint32_t c,uint32_t d) {
    *(volatile uint64_t*)h += a+b+c+d;
}
void leaf5(void *h,uint32_t a,uint32_t b,uint32_t c,int32_t d,uint32_t e) {
    *(volatile uint64_t*)h += a+b+c+(uint32_t)d+e;
}
// Deliberately require a native frame. Fast may call this, Direct must refuse.
void stack4(void *h,uint32_t a,uint32_t b,uint32_t c,uint32_t d) {
    volatile uint64_t scratch[256];
    for (unsigned i=0; i<256;i++) scratch[i]=i+a;
    *(uint64_t*)h = scratch[b&255]+c+d;
}
// All six words are live. A callback may reenter Go or interrupt the loop.
// The draw decision is made for each step in the native routine.
int32_t render(uintptr_t context, uintptr_t cb, uintptr_t draw, uintptr_t indexed, uintptr_t n, uintptr_t kind) {
    if (!cb || !draw || (kind && !indexed)) return -17;
    for (uintptr_t i=0; i<n; ++i) {
        if (context && !((uintptr_t(*)(uintptr_t))context)(i)) return -23;
        if (kind==1 || (kind==2 && (i&1)))
            ((draw5)indexed)((void*)cb,3,1,1,-1,7);
        else
            ((draw4)draw)((void*)cb,3,1,0,0);
    }
    return 37;
}
uint64_t counters[32];
void ordered4(void *h, uint32_t a,uint32_t b,uint32_t c,uint32_t d) {
    uint64_t *p=h;
    *p=*p*10+(a==3 && b==1 && c==0 && d==0 ? 4 : 9);
}
void ordered5(void *h,uint32_t a,uint32_t b,uint32_t c,int32_t d,uint32_t e) {
    uint64_t *p=h;
    *p=*p*10+(a==3 && b==1 && c==1 && d==-1 && e==7 ? 5 : 9);
}

// Raw ABI control. Call the same address with the same arguments as Go.
int32_t baseline(uintptr_t target, uintptr_t h, uintptr_t n, uintptr_t x, uintptr_t y, uintptr_t z) {
    if (x) {
        draw5 fn = (draw5)target;
        for (uintptr_t i=0; i<n; ++i) fn((void*)h,3,1,1,-1,7);
    } else {
        draw4 fn = (draw4)target;
        for (uintptr_t i=0; i<n; ++i) fn((void*)h,3,1,0,0);
    }
    return 0;
}

// Independent register probes catch permutations hidden by a sum.
#define SLOT(arg) void slot_##arg(void *h, uint32_t a, uint32_t b, uint32_t c, int32_t d, uint32_t e) { *(uint32_t*)h = arg; }
SLOT(a)
SLOT(b)
SLOT(c)
SLOT(d)
SLOT(e)

// Keep ABI oracles in a separate shared object. The host compiler chooses
// all register assignments and temporary storage independently of Go.
#include <stdarg.h>
typedef struct { uint64_t x, y, z; } wide;
typedef struct { double a, b, c, d; } four_d;
typedef struct { double a; uint64_t b; } split;
typedef wide (*wide_cb)(uint64_t,wide,four_d,uint64_t);
wide map_wide(wide_cb cb,wide x,four_d v,uint64_t tag) {
    x.y += tag;
    return cb(19,x,v,tag+1);
}
four_d rotate(four_d v) {
    return (four_d){v.b, v.c, v.d, v.a};
}
split pressure(uint64_t a,uint64_t b,uint64_t c,uint64_t d,uint64_t e,uint64_t f,
               uint64_t g,split m,double n,uint64_t z) {
    return (split){m.a+n, m.b+a+2*b+3*c+4*d+5*e+6*f+7*g+8*z};
}
double variadic_doubles(int n,...) {
    double sum=0;
    va_list ap;
    va_start(ap,n);
    for (int i=0; i<n; ++i) sum+=(i+1)*va_arg(ap,double);
    va_end(ap);
    return sum;
}
typedef uint64_t (*many_cb)(uint64_t,uint64_t,uint64_t,uint64_t,uint64_t,
                            uint64_t,uint64_t,uint64_t,uint64_t,uint64_t);
uint64_t apply_many(many_cb cb) { return cb(1,2,3,4,5,6,7,8,9,10); }
void record_eight(uint64_t a,uint64_t b,uint64_t c,uint64_t d,uint64_t e,uint64_t f,uint64_t g,uint64_t h) {
    counter = a+2*b+3*c+4*d+5*e+6*f+7*g+8*h;
}

void reset_counter(void) { counter = 0; }

// Run a reentrant callback before publishing both the result and errno.
// Receiving the TLS accessor as an argument keeps the fixture freestanding.
void record_void(uintptr_t (*cb)(uintptr_t), int *(*error_slot)(void),
                 uint32_t a, int32_t b, uint64_t c, uint32_t d) {
    counter = cb(c) + (uint64_t)a + 3*(int64_t)b + 5*(uint64_t)d;
    *error_slot() = 123;
}

void record_seven(uint64_t a,uint64_t b,uint64_t c,uint64_t d,uint64_t e,uint64_t f,uint64_t g) {
    counter = a+2*b+3*c+4*d+5*e+6*f+7*g;
}

void record_tail(uintptr_t (*cb)(uintptr_t), int *(*error_slot)(void),
                 uint32_t a, int32_t b, uint64_t c, uint32_t d,
                 int32_t offset, const volatile uint64_t *last) {
    uint64_t result = cb(c);
    counter = result + (uint64_t)a + 3*(int64_t)b + 5*(uint64_t)d + 7*(int64_t)offset + 11*(*last);
    *error_slot() = 456;
}

void record_ten(uint64_t a, uint32_t b, uint32_t c, uint32_t d, uint32_t e,
                const uint64_t *f, uint32_t g, const uint64_t *h, uint32_t i,
                const uint64_t *j) {
    counter = a + 2*b + 3*c + 4*d + 5*e + 6*(*f) + 7*g + 8*(*h) + 9*(uint64_t)i + 10*(*j);
}

void record_tenth_double(uint64_t a, uint64_t b, uint64_t c, uint64_t d,
                         uint64_t e, uint64_t f, uint64_t g, uint64_t h,
                         uint64_t i, double j) {
    counter = a+b+c+d+e+f+g+h+i + (j == 10.5 ? 21 : 0);
}

int32_t status32(uintptr_t (*cb)(uintptr_t), int *(*error_slot)(void)) {
    uintptr_t result = cb(19);
    *error_slot() = 789;
    return -(int32_t)result;
}

uint64_t status64(int *(*error_slot)(void), uint64_t value) {
    *error_slot() = 654;
    return value + 1;
}
