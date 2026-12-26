// System Keychain adapter for the launch daemon. No secret in argv or logs.
#include <Security/Security.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

int main(int argc, char **argv) {
    if (getuid() != 0 || geteuid() != 0 || argc != 3 || strlen(argv[2]) != 36 ||
        (strcmp(argv[1], "read") && strcmp(argv[1], "create"))) return 1;
    const char service[] = "ru.endlessnet.client.state";
    SecKeychainRef chain = NULL;
    if (SecKeychainSetUserInteractionAllowed(false) != errSecSuccess ||
        SecKeychainOpen("/Library/Keychains/System.keychain", &chain) != errSecSuccess) return 1;
    UInt32 size = 0;
    void *bytes = NULL;
    OSStatus status = SecKeychainFindGenericPassword(chain, sizeof(service)-1, service,
        36, argv[2], &size, &bytes, NULL);
    if (status == errSecItemNotFound && !strcmp(argv[1], "create")) {
        unsigned char key[32];
        if (SecRandomCopyBytes(kSecRandomDefault, sizeof(key), key)) return 1;
        status = SecKeychainAddGenericPassword(chain, sizeof(service)-1, service,
            36, argv[2], sizeof(key), key, NULL);
        memset_s(key, sizeof(key), 0, sizeof(key));
        if (status != errSecSuccess) return 1;
        status = SecKeychainFindGenericPassword(chain, sizeof(service)-1, service,
            36, argv[2], &size, &bytes, NULL);
    }
    if (status != errSecSuccess || size != 32) return 1;
    int ok = fwrite(bytes, 1, size, stdout) == size && fflush(stdout) == 0;
    SecKeychainItemFreeContent(NULL, bytes);
    CFRelease(chain);
    return ok ? 0 : 1;
}
