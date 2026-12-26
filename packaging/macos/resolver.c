// Temporary store entries are removed by configd when this session dies.
#include <SystemConfiguration/SystemConfiguration.h>
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>

static void append(CFMutableArrayRef array, const char *name) {
    CFStringRef s = CFStringCreateWithCString(NULL, name, kCFStringEncodingUTF8);
    if (!s) exit(1);
    CFArrayAppendValue(array, s);
    CFRelease(s);
}

int main(int argc, char **argv) {
    if (getuid() || geteuid() || argc < 3) return 1;
    SCDynamicStoreRef store = SCDynamicStoreCreate(NULL, CFSTR("EndlessNet"), NULL, NULL);
    if (!store) return 1;
    CFStringRef path = CFStringCreateWithFormat(NULL, NULL,
        CFSTR("State:/Network/Service/EndlessNet-%d/DNS"), getpid());
    CFMutableDictionaryRef dns = CFDictionaryCreateMutable(NULL, 0,
        &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
    CFMutableArrayRef servers = CFArrayCreateMutable(NULL, 0, &kCFTypeArrayCallBacks);
    CFMutableArrayRef domains = CFArrayCreateMutable(NULL, 0, &kCFTypeArrayCallBacks);
    CFMutableArrayRef search = CFArrayCreateMutable(NULL, 0, &kCFTypeArrayCallBacks);
    append(servers, "127.0.0.1");
    int port = atoi(argv[1]);
    if (port <= 0 || port > 65535) return 1;
    CFNumberRef number = CFNumberCreate(NULL, kCFNumberIntType, &port);
    CFDictionarySetValue(dns, kSCPropNetDNSServerAddresses, servers);
    CFDictionarySetValue(dns, kSCPropNetDNSServerPort, number);
    for (int i=2;i<argc;i++) {
        const char *name = argv[i];
        if (*name == '~') name++;
        else append(search, name);
        append(domains, name);
    }
    CFDictionarySetValue(dns, kSCPropNetDNSSupplementalMatchDomains, domains);
    CFDictionarySetValue(dns, kSCPropNetDNSSupplementalMatchDomainsNoSearch, kCFBooleanTrue);
    if (CFArrayGetCount(search)) CFDictionarySetValue(dns, kSCPropNetDNSSearchDomains, search);
    if (!SCDynamicStoreAddTemporaryValue(store, path, dns)) return 1;
    if (puts("ready") < 0 || fflush(stdout)) return 1;
    // stdin belongs only to the daemon. EOF also covers abnormal exit.
    while (getchar()!=EOF) {}
    CFRelease(store);
    return 0;
}
