import React, { createContext, useContext, useEffect, PropsWithChildren, useState, useMemo, JSX } from "react";
import PageLoadingIndicator from "./PageLoadingIndicator";
import DefaultPageLoader from "./DefaultPageLoader"
import ErrorModal from "./ErrorModal";
import { NotImplementedError } from "../internal/errors";
import { UpdatePayload } from "vite";

// ###################################################
// #                  Load pages
// ###################################################
const pages = import.meta.glob("../pages/**/*.tsx", { eager: false });

export interface PageData {
    pageComponent: React.ComponentType | null;
    url: string;
    component: string;
    title: string;
    props: { [key: string]: any };
    state: { [key: string]: any };
    sSig: string;
    setTitle: (title: string) => void;
}

interface Props {
    initialPage: PageData;
    pageLoadingIndicator?: JSX.Element
    pageLoader?: React.ComponentType | null
}

export interface RouterContextProps {
    //  isLoading: boolean;
    page: PageData;
    navigate: (url: string) => void;
    reload: () => void;
    fakeError: () => void;
}

type BeforeNavigateCallback = () => boolean;

interface RoutingError {
    show: boolean;
    type: string;
    message: string;
    error?: Error;
}

const setTitle = (title: string) => {
    document.title = (document.querySelector('meta[name="titleFormat"]')?.getAttribute("content") ?? "{title}").replace(
        "{title}",
        title
    );
};

const emptyPage: PageData = {
    pageComponent: DefaultPageLoader,
    component: "",
    title: "",
    url: "",
    props: {},
    state: {},
    sSig: "",
    setTitle: setTitle,
};

const RouterContext = createContext<RouterContextProps>({
    navigate: (url: string) => {},
    reload: () => {},
    fakeError: () => {},
    page: emptyPage,
});


export const RouterProvider = ({ initialPage, pageLoadingIndicator = <PageLoadingIndicator />, pageLoader = null, children }: PropsWithChildren<Props>) => {
    // const [beforeNavigateListeners, setBeforeNavigateListeners] = useState<BeforeNavigateCallback[]>([]);
    const [routingError, setRoutingError] = useState<RoutingError | null>(null);
        
    const [page, setPage] = useState<PageData>({
        pageComponent: pageLoader,
        url: initialPage.url,
        component: initialPage.component,
        props: initialPage.props,
        title: initialPage.title,
        state: initialPage.state,
        sSig: initialPage.sSig,
        setTitle: setTitle,
    });

    useEffect(() => {
        const handleReload = (e: UpdatePayload) => {
            e.updates.forEach((update) => {
                let moduleRequest = update.acceptedPath !== `/js/pages/${page.component}.tsx`
                    ? update
                    : {
                        acceptedPath: `/js/pages/${page.component}.tsx`,
                        explicitImportRequired: false,
                        isWithinCircularImport: false,
                        timestamp: Date.now(),
                    };

                import(/* @vite-ignore */ `/assets/dist` + moduleRequest.acceptedPath + "?t=" + Date.now())
                    .then((mod: any) => {
                        setPage({ ...page, setTitle: setTitle, pageComponent: mod.default });
                    })
                    .catch((error: any) => {
                        console.error("failed to hot reload dynamic component: ", error);
                    });
            });
        };

        import.meta.hot?.on("vite:afterUpdate", handleReload);
        return () => import.meta.hot?.off("vite:afterUpdate", handleReload);
    })

    const fetchPageComponent = async (page: any) => {
        const pageComp = pages[`../pages/${page.component}.tsx`];
        if (!pageComp) {
            console.error("page component not found");
            setRoutingError({
                show: true,
                type: "not-found",
                message: `The page component "${page.component}" could not be found.`,
            });
            document.dispatchEvent(new CustomEvent("pageload-ended"));
            return;
        }
        
        try {
            const mod: any = await pageComp();
            setPage({ ...page, setTitle: setTitle, pageComponent: mod.default });
            setTitle(page.title);
        } catch (err: any) {
            // TODO: show nice error dialog
            console.error("Error loading page component:", err);
            console.error(err);
            setRoutingError({
                show: true,
                type: "error",
                message: "Could not load component. Error: " + err,
                error: err,
            });
        } finally {
            document.dispatchEvent(new CustomEvent("pageload-ended"));
        }
    };
    
    const handleNavigationResolvement = (result: NavigationResponse) => {
        if (result.pageData.component === "") {
            throw new Error("No page component found in response");
        }
        
        if (result.response.object.status < 200 || result.response.object.status > 299) {
            throw new NotImplementedError("No handling of outside 200 range responses is implemented");
        }
        
        fetchPageComponent(result.pageData);
    };
    
    const handleNavigationError = (result: NavigationResponse) => {
        if (result.type === "no-json-response") {
            window.location.href = result.request.url;
            return;
        }
        
        setRoutingError({
            show: true,
            type: result.type,
            message: result.errorMessage,
            error: result.caughtError as Error,
        });
        
        document.dispatchEvent(new CustomEvent("pageload-ended"));
        // TODO: make this a nicer implementation
        console.error(result.errorMessage);
        console.error(result.caughtError);
        // throw new Error(result.errorMessage);
    };
    
    useEffect(() => {
        fetchPageComponent(page);
        history.replaceState(
            {
                component: page.component,
                url: page.url,
            },
            "",
            page.url
        );
        
        window.addEventListener("popstate", (event: PopStateEvent) => {
            if (!event.state) return;
            
            document.dispatchEvent(new CustomEvent("pageload-started"));
            performNavigationRequest("GET", event.state.url, {}, {}, page, true)
            .then(handleNavigationResolvement)
            .catch(handleNavigationError);
        });
    }, []);
    
    // ###################################################
    // #                Context Methods
    // ###################################################
    const navigate = (url: string) => {
        document.dispatchEvent(new CustomEvent("pageload-started"));
        performNavigationRequest("GET", url, {}, null, page, false)
        .then(handleNavigationResolvement)
        .catch(handleNavigationError);
    };
    
    const reload = () => {
        document.dispatchEvent(new CustomEvent("pageload-started"));
        performNavigationRequest("GET", page.url, {}, null, page, false)
        .then(handleNavigationResolvement)
        .catch(handleNavigationError);
    };
    
    const fakeError = () => {
        setRoutingError({
            show: true,
            message: "This is a fake error",
            type: "generic-error",
        });
    };
    
    // ###################################################
    // #              Context Rendering
    // ###################################################
    return (
        <RouterContext.Provider value={{ navigate, reload, page, fakeError }}>
            {pageLoadingIndicator}

            {children}

            {routingError ? (
                <ErrorModal
                isOpen={routingError?.show ?? false}
                error={{
                    type: "fetch_failed",
                    message: "Something went wrong while ",
                    details: routingError.message,
                    stack: routingError.error?.stack ?? "",
                    timestamp: new Date(),
                }}
                onClose={() => {
                    setRoutingError((prev: RoutingError|null) => {
                        return { ...(prev ?? {}), show: false } as RoutingError;
                    });
                    
                    setTimeout(() => setRoutingError(null), 500);
                }}
                />
            ) : null}
        </RouterContext.Provider>
    );
};

export const useRouter = (): RouterContextProps => {
    const context = useContext(RouterContext);
    if (!context) {
        throw new Error("useRouter must be used within a RouterProvider");
    }
    return context;
};

export const usePage = (): PageData => {
    const context = useContext(RouterContext);
    if (!context) {
        throw new Error("usePage must be used within a RouterProvider");
    }
    return context.page;
};

interface NavigationResponse {
    type: "error" | "resolved" | "not-found" | "no-json-response";
    errorMessage: string;
    caughtError: unknown;
    pageData: Omit<PageData, "setTitle">;
    response: { object: Response; rawBody: string | null; decodedBody: object | null };
    request: { url: string; headers: { [key: string]: string }; body: any; replaceHistory: boolean };
}

async function performNavigationRequest(
    method: string,
    url: string,
    headers: { [key: string]: string } = {},
    body: any = null,
    currentPage: PageData,
    replaceHistory: boolean = false
): Promise<NavigationResponse> {
    const request = {
        url: url,
        method: method,
        body: body,
        replaceHistory: replaceHistory,
        headers: {
            ...headers,
            "X-Momentum": "true",
            "X-Momentum-State": currentPage.sSig,
        },
    };
    
    return new Promise(async (resolve, reject) => {
        try {
            const response = await fetch(request.url, {
                method: request.method,
                redirect: "follow",
                credentials: "same-origin",
                headers: request.headers,
            });
            
            // @ts-ignore we're building this object along the way
            const result: NavigationResponse = {
                request: request,
                response: { object: response, rawBody: null, decodedBody: null },
            };
            
            // Handling non json responses 
            if (response.headers.has("Content-Type") && response.headers.get("Content-Type") !== "application/json") {
                return reject({ ...result, type: "no-json-response", errorMessage: "Non JSON Response received" });
            }
            
            if (response.status === 404) {
                return resolve({ ...result, type: "not-found" });
            }
            
            try {
                result.response.rawBody = await response.text();
                result.pageData = JSON.parse(result.response.rawBody);
            } catch (error) {
                return reject({
                    ...result,
                    type: "error",
                    errorMessage: "Failed to parse json response body",
                    caughtError: error,
                });
            }
            
            if (!result.pageData.props) {
                result.pageData.props = {};
            }
            
            if (!result.pageData.state) {
                result.pageData.state = currentPage.state;
                result.pageData.sSig = currentPage.sSig;
            }
            
            if (!result.pageData.url || result.pageData.url === "") {
                result.pageData.url = url;
            }
            
            const historyState = {
                component: result.pageData.component,
                url: result.pageData.url,
            };
            
            if (replaceHistory) {
                history.replaceState(historyState, "", url);
            } else {
                history.pushState(historyState, "", url);
            }
            
            return resolve({ ...result, type: "resolved" });
        } catch (error) {
            return reject({
                type: "unexpected-error",
                errorMessage: "An error occurred white performing the request",
                caughtError: error,
            });
        }
    });
}
