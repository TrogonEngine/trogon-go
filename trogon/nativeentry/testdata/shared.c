// Freestanding AArch64 glibc host for verify-shared. Link directly with
// libc.so.6 so the cross test needs no target headers or startup objects.
#include <stddef.h>
#include <stdint.h>

__asm__(".global _start\n"
        "_start:\n"
        "mov x29, xzr\n"
        "mov x30, xzr\n"
        "mov x5, x0\n"
        "ldr x1, [sp]\n"
        "add x2, sp, #8\n"
        "mov x6, sp\n"
        "adrp x0, main\n"
        "add x0, x0, :lo12:main\n"
        "mov x3, xzr\n"
        "mov x4, xzr\n"
        "bl __libc_start_main\n"
        "brk #0\n");

typedef unsigned long pthread_t;
extern int pthread_create(pthread_t *, const void *, void *(*)(void *), void *);
extern int pthread_join(pthread_t, void **);
extern int gettid(void);
extern void *dlopen(const char *, int);
extern void *dlsym(void *, const char *);
extern int dlclose(void *);
extern char *dlerror(void);
extern int puts(const char *);
static int32_t (*entry)(void *, void *, size_t);

static void *worker(void *arg) {
    int32_t tid = gettid(), id = *(int32_t *)arg;
    for (int i = 0; i < 8; ++i) {
        if (entry(&id, &tid, ((size_t)1 << 33) + 4) != -id || tid != gettid())
            return NULL;
    }
    return arg;
}

int main(int argc, char **argv) {
    if (argc != 2)
        return 1;
    void *lib = dlopen(argv[1], 2); // RTLD_NOW
    if (!lib) {
        puts(dlerror());
        return 2;
    }
    entry = dlsym(lib, "TrogonSharedEntry");
    if (!entry) {
        puts(dlerror());
        return 3;
    }
    pthread_t threads[8];
    int32_t ids[8];
    for (int i = 0; i < 8; ++i) {
        ids[i] = i + 1;
        if (pthread_create(&threads[i], NULL, worker, &ids[i]))
            return 4;
    }
    for (int i = 0; i < 8; ++i) {
        void *ret = NULL;
        if (pthread_join(threads[i], &ret) || ret != &ids[i])
            return 5;
    }
    if (entry(NULL, NULL, 0) != -2)
        return 6;
    if (dlclose(lib))
        return 7;
    lib = dlopen(argv[1], 2);
    if (!lib || dlsym(lib, "TrogonSharedEntry") != (void *)entry)
        return 8;
    int32_t query = 0;
    if (entry(&query, NULL, 0) != 64)
        return 9;
    puts("PASS ARM64 dlopen, concurrent entry, package init barrier, GC, thread affinity, panic containment and reopen");
    return 0;
}
