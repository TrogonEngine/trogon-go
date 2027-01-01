// Linux glibc test library. Keep this freestanding so clang can target
// ARM64 without a cross C SDK. Symbol resolution happens at dlopen.
#include <stddef.h>
#include <stdint.h>

extern int32_t TrogonEntry(void *, size_t);
typedef unsigned long pthread_t;
extern int pthread_create(pthread_t *, const void *, void *(*)(void *), void *);
extern int pthread_join(pthread_t, void **);

struct input {
    int32_t id;
    int32_t value;
};

static void *worker(void *arg) {
    int32_t id = *(int32_t *)arg;
    for (int i = 0; i < 8; ++i) {
        struct input request = {id, 17 + i};
        if (TrogonEntry(&request, sizeof request) != id * 2 + 17 + i)
            return NULL;
    }
    return arg;
}

int32_t exercise(int32_t ready) {
    struct input direct = {0, 123};
    int32_t result = TrogonEntry(&direct, sizeof direct);
    if (!ready)
        return result;
    if (result != 123)
        return 1;
    if (TrogonEntry(NULL, 0) != -2)
        return 2;
    if (TrogonEntry(&direct, (size_t)1 << 33) != -3)
        return 3;

    enum { count = 8 };
    static int32_t ids[count];
    pthread_t threads[count];
    int n = 0;
    for (; n < count; ++n) {
        ids[n] = n + 1;
        if (pthread_create(&threads[n], NULL, worker, &ids[n]) != 0)
            break;
    }
    int32_t status = n == count ? 0 : 4;
    for (int i = 0; i < n; ++i) {
        void *ret = NULL;
        if (pthread_join(threads[i], &ret) != 0 || ret != &ids[i])
            status = 5;
    }
    return status;
}

// The resolver has the same calling convention as vkGetInstanceProcAddr.
void *resolve(void *handle, const char *name) {
    if ((uintptr_t)handle != 0x123456789abcdef0ULL || name[0] != 'x' || name[1] != 0)
        return NULL;
    return (void *)exercise;
}

extern char *getenv(const char *);
int32_t environment(void) {
    const char *s = getenv("TROGON_NATIVE_TEST");
    return s ? (unsigned char)s[0] : -1;
}

// Exercise a callback while the caller's output buffer is live.
int32_t output(uint32_t *out) {
    struct input direct = {0, 123};
    if (*out != 0 || TrogonEntry(&direct, sizeof direct) != 123)
        return 1;
    *out = 0xfedcba98;
    return -123;
}

// Independent ABI oracle for the Go signature planner.
#include <stdarg.h>
struct pair { uint64_t a; double b; };
struct triple { uint64_t a, b, c; };

struct pair mixed(struct pair in, double scale, uint64_t add) {
    return (struct pair){in.a + add, in.b * scale};
}
struct triple large(uint64_t n) {
    return (struct triple){n, n + 1, n + 2};
}
uint64_t weighted(uint64_t count, ...) {
    va_list args;
    va_start(args, count);
    uint64_t total = 0;
    for (uint64_t i = 1; i <= count; ++i)
        total += i * va_arg(args, uint64_t);
    va_end(args);
    return total;
}
uint64_t invoke(uint64_t (*callback)(uint64_t), uint64_t arg) {
    return callback(arg);
}
static uint64_t state;
void record(uint64_t value) { state = state * 10 + value; }
uint64_t recorded(void) { return state; }
