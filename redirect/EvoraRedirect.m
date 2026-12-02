#import <Foundation/Foundation.h>
#import <objc/runtime.h>
#import <curl/curl.h>
#import <stdarg.h>

static NSString *const EvoraDefaultBackend = @"http://127.0.0.1:3551";
static NSString *const EvoraBackendArgument = @"-backend=";

static NSURLComponents *backendComponents;
static BOOL loggingEnabled;

static NSArray<NSString *> *redirectedDomains(void) {
    static NSArray<NSString *> *domains;
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        domains = @[
            @"game-social.epicgames.com",
            @"ol.epicgames.com",
            @"ol.epicgames.net",
            @"on.epicgames.com",
            @"ak.epicgames.com",
            @"epicgames.dev",
        ];
    });
    return domains;
}

static void EvoraLog(NSString *format, ...) {
    if (!loggingEnabled) {
        return;
    }
    va_list args;
    va_start(args, format);
    NSString *message = [[NSString alloc] initWithFormat:format arguments:args];
    va_end(args);
    NSLog(@"[EvoraRedirect] %@", message);
}

static NSString *resolveBackend(void) {
    for (NSString *argument in NSProcessInfo.processInfo.arguments) {
        if ([argument hasPrefix:EvoraBackendArgument]) {
            return [argument substringFromIndex:EvoraBackendArgument.length];
        }
    }
    NSString *fromEnvironment = NSProcessInfo.processInfo.environment[@"EVORA_BACKEND"];
    if (fromEnvironment.length > 0) {
        return fromEnvironment;
    }
    return EvoraDefaultBackend;
}

static BOOL shouldRedirect(NSURL *url) {
    NSString *host = url.host.lowercaseString;
    if (host.length == 0) {
        return NO;
    }
    for (NSString *domain in redirectedDomains()) {
        if ([host isEqualToString:domain] || [host hasSuffix:[@"." stringByAppendingString:domain]]) {
            return YES;
        }
    }
    return NO;
}

static NSURL *redirectURL(NSURL *url) {
    if (url == nil || backendComponents == nil || !shouldRedirect(url)) {
        return url;
    }
    NSURLComponents *original = [NSURLComponents componentsWithURL:url resolvingAgainstBaseURL:NO];
    NSURLComponents *target = [backendComponents copy];
    NSString *basePath = [backendComponents.percentEncodedPath stringByTrimmingCharactersInSet:[NSCharacterSet characterSetWithCharactersInString:@"/"]];
    NSString *path = original.percentEncodedPath.length > 0 ? original.percentEncodedPath : @"/";
    target.percentEncodedPath = basePath.length > 0 ? [NSString stringWithFormat:@"/%@%@", basePath, path] : path;
    target.percentEncodedQuery = original.percentEncodedQuery;
    target.percentEncodedFragment = original.percentEncodedFragment;
    NSURL *redirected = target.URL ?: url;
    EvoraLog(@"%@ -> %@", url.absoluteString, redirected.absoluteString);
    return redirected;
}

static void replaceMethod(Class cls, SEL selector, id (^makeBlock)(IMP original)) {
    Method method = class_getInstanceMethod(cls, selector);
    if (method == NULL) {
        EvoraLog(@"missing %@ on %@", NSStringFromSelector(selector), NSStringFromClass(cls));
        return;
    }
    IMP original = method_getImplementation(method);
    IMP replacement = imp_implementationWithBlock(makeBlock(original));
    if (!class_addMethod(cls, selector, replacement, method_getTypeEncoding(method))) {
        method_setImplementation(method, replacement);
    }
}

static void hookFoundation(void) {
    replaceMethod(NSMutableURLRequest.class, @selector(setURL:), ^id(IMP original) {
        return ^(NSMutableURLRequest *request, NSURL *url) {
            ((void (*)(id, SEL, NSURL *))original)(request, @selector(setURL:), redirectURL(url));
        };
    });

    replaceMethod(NSURLRequest.class, @selector(initWithURL:cachePolicy:timeoutInterval:), ^id(IMP original) {
        return ^id(NSURLRequest *request, NSURL *url, NSURLRequestCachePolicy policy, NSTimeInterval timeout) {
            return ((id (*)(id, SEL, NSURL *, NSURLRequestCachePolicy, NSTimeInterval))original)(
                request, @selector(initWithURL:cachePolicy:timeoutInterval:), redirectURL(url), policy, timeout);
        };
    });

    replaceMethod(NSURLSession.class, @selector(dataTaskWithURL:), ^id(IMP original) {
        return ^id(NSURLSession *session, NSURL *url) {
            return ((id (*)(id, SEL, NSURL *))original)(session, @selector(dataTaskWithURL:), redirectURL(url));
        };
    });

    replaceMethod(NSURLSession.class, @selector(dataTaskWithURL:completionHandler:), ^id(IMP original) {
        return ^id(NSURLSession *session, NSURL *url, id completion) {
            return ((id (*)(id, SEL, NSURL *, id))original)(session, @selector(dataTaskWithURL:completionHandler:), redirectURL(url), completion);
        };
    });
}

static CURLcode evora_curl_easy_setopt(CURL *handle, CURLoption option, ...) {
    va_list args;
    va_start(args, option);
    void *value = va_arg(args, void *);
    va_end(args);

    if (option == CURLOPT_URL && value != NULL) {
        @autoreleasepool {
            NSURL *url = [NSURL URLWithString:[NSString stringWithUTF8String:(const char *)value]];
            NSURL *redirected = redirectURL(url);
            if (redirected != url) {
                return curl_easy_setopt(handle, CURLOPT_URL, redirected.absoluteString.UTF8String);
            }
        }
    }
    return curl_easy_setopt(handle, option, value);
}

__attribute__((used, section("__DATA,__interpose"))) static const struct {
    const void *replacement;
    const void *original;
} curlInterpose = {(const void *)evora_curl_easy_setopt, (const void *)curl_easy_setopt};

__attribute__((constructor)) static void EvoraRedirectLoad(void) {
    @autoreleasepool {
        loggingEnabled = NSProcessInfo.processInfo.environment[@"EVORA_REDIRECT_LOG"] != nil;
        NSString *backend = resolveBackend();
        backendComponents = [NSURLComponents componentsWithString:backend];
        if (backendComponents.scheme == nil || backendComponents.host == nil) {
            NSLog(@"[EvoraRedirect] invalid backend URL: %@", backend);
            backendComponents = nil;
            return;
        }
        hookFoundation();
        NSLog(@"[EvoraRedirect] redirecting Epic services to %@", backend);
    }
}
