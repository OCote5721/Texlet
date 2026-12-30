// Local fixtures only. Run both unrestricted and via the production launcher.
#include <arpa/inet.h>
#include <errno.h>
#include <fcntl.h>
#include <stdio.h>
#include <stdlib.h>
#include <sys/resource.h>
#include <unistd.h>

static int check(int fd, int restricted, const char *op) {
    if (fd >= 0) close(fd);
    if (restricted ? (fd < 0 && (errno == EPERM || errno == EACCES)) : fd >= 0) return 0;
    fprintf(stderr, "unexpected %s result %d, errno %d\n", op, fd, errno);
    return 1;
}

int main(int argc, char **argv) {
    if (argc != 4) return 2;
    int restricted = atoi(argv[1]);
    int failed = check(open("own", O_CREAT | O_WRONLY, 0600), 0, "own write");
    failed |= check(open(argv[2], O_RDONLY), restricted, "external read");
    failed |= check(open(argv[2], O_WRONLY), restricted, "external write");
    failed |= check(open("alias", O_RDONLY), restricted, "symlink read");
    struct sockaddr_in addr = {.sin_family = AF_INET, .sin_port = htons(atoi(argv[3])),
                               .sin_addr.s_addr = htonl(INADDR_LOOPBACK)};
    int sock = socket(AF_INET, SOCK_STREAM, 0);
    if (sock >= 0 && connect(sock, (struct sockaddr *)&addr, sizeof(addr)) < 0) sock = -1;
    failed |= check(sock, restricted, "loopback");
    if (restricted) {
        struct rlimit lim;
        if (getrlimit(RLIMIT_FSIZE, &lim) || lim.rlim_max > (32ULL << 20)) return 3;
        if (getrlimit(RLIMIT_CPU, &lim) || lim.rlim_max > 20) return 4;
        if (getenv("TEXLET_PRIVATE_CANARY") || getenv("TEXINPUTS")) return 5;
        pid_t pid = fork();
        if (pid == 0) _exit(0);
        if (pid != -1 || errno != EPERM) return 6;
        execl("/usr/bin/false", "false", NULL);
        if (errno != EPERM && errno != EACCES) return 7;
    }
    return failed ? 1 : 0;
}
