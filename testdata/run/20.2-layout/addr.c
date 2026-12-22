#define _GNU_SOURCE
#include <arpa/inet.h>
#include <fcntl.h>
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <poll.h>
#include <stddef.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/uio.h>
#include <sys/un.h>

/* The addresses as C makes them: each returns its size. */

int c_inet4(unsigned char *out) {
    struct sockaddr_in a;
    memset(&a, 0, sizeof a);
    a.sin_family = AF_INET;
    a.sin_port = htons(8080);
    inet_pton(AF_INET, "192.0.2.7", &a.sin_addr);
    memcpy(out, &a, sizeof a);
    return (int)sizeof a;
}

int c_inet6(unsigned char *out) {
    struct sockaddr_in6 a;
    memset(&a, 0, sizeof a);
    a.sin6_family = AF_INET6;
    a.sin6_port = htons(443);
    inet_pton(AF_INET6, "2001:db8::7", &a.sin6_addr);
    a.sin6_scope_id = 3;
    memcpy(out, &a, sizeof a);
    return (int)sizeof a;
}

int c_unix(unsigned char *out) {
    struct sockaddr_un a;
    memset(&a, 0, sizeof a);
    a.sun_family = AF_UNIX;
    strcpy(a.sun_path, "/run/x.sock");
    int n = (int)(offsetof(struct sockaddr_un, sun_path) + strlen(a.sun_path) + 1);
    memcpy(out, &a, (size_t)n);
    return n;
}

int c_poll(unsigned char *out) {
    struct pollfd p = {7, POLLIN | POLLOUT, POLLERR};
    memcpy(out, &p, sizeof p);
    return (int)sizeof p;
}

int c_msghdr(unsigned char *out) {
    struct msghdr m;
    memset(&m, 0, sizeof m);
    m.msg_name = (void *)0x11111111;
    m.msg_namelen = 0x22;
    m.msg_iov = (void *)0x33333330;
    m.msg_iovlen = 4;
    m.msg_control = (void *)0x55555555;
    m.msg_controllen = 0x66;
    m.msg_flags = MSG_TRUNC;
    memcpy(out, &m, sizeof m);
    return (int)sizeof m;
}

int c_iovec(unsigned char *out) {
    struct iovec v = {(void *)0x77777777, 8};
    memcpy(out, &v, sizeof v);
    return (int)sizeof v;
}

/* The numbers, in the order of the program. */
static const int numbers[] = {
    AF_UNIX, AF_INET, AF_INET6, SOCK_STREAM, SOCK_DGRAM, SOCK_RAW, SOCK_SEQPACKET,
    IPPROTO_TCP, IPPROTO_UDP, IPPROTO_IPV6, SOL_SOCKET, SO_REUSEADDR, SO_TYPE, SO_ERROR,
    SO_BROADCAST, SO_SNDBUF, SO_RCVBUF, SO_KEEPALIVE, SO_LINGER, TCP_NODELAY, TCP_KEEPIDLE,
    TCP_KEEPINTVL, TCP_KEEPCNT, IPV6_V6ONLY, IP_MULTICAST_IF, IP_MULTICAST_TTL,
    IP_MULTICAST_LOOP, IP_ADD_MEMBERSHIP, IPV6_MULTICAST_IF, IPV6_MULTICAST_HOPS,
    IPV6_MULTICAST_LOOP, IPV6_JOIN_GROUP, SHUT_RD, SHUT_WR, SHUT_RDWR,
    POLLIN, POLLOUT, POLLERR, POLLHUP, POLLNVAL,
    MSG_TRUNC, MSG_CTRUNC, MSG_CMSG_CLOEXEC,
};

int c_number(int i) {
    return i < (int)(sizeof numbers / sizeof numbers[0]) ? numbers[i] : -1;
}
