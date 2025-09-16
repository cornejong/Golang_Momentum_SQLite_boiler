import React from "react";
import { usePage } from "@/momentum/RouterProvider";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";

const queryClient = new QueryClient({
    defaultOptions: {
        queries: {
            gcTime: 1000 * 60 * 60 * 24, // 24 hours
        },
    },
});

export default function App() {
    const page = usePage();
    
    return (
        <QueryClientProvider client={queryClient}>
            {page.pageComponent ? <page.pageComponent {...page.props} /> : null}
        </QueryClientProvider>
    );
}

