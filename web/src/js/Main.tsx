import React from "react";
import ReactDOM from "react-dom/client";

import App from "./App";
import { PageData, RouterProvider } from "./momentum/RouterProvider";
import ApplicationErrorBoundary, { ApplicationEnvironment } from "./momentum/ApplicationErrorBoundary";

import "../scss/main.scss";

const pageDataElement = document.getElementById("momentum-page-data");
const initialPageData = pageDataElement ? JSON.parse(pageDataElement.textContent || "{}") : null;
const applicationEnvironment =
    document.querySelector('meta[name="environment"]')?.getAttribute("content") ?? "development";

const root = ReactDOM.createRoot(document.getElementById("app")!);
root.render(
    <ApplicationErrorBoundary applicationEnvironment={applicationEnvironment as ApplicationEnvironment}>
        <RouterProvider initialPage={initialPageData as PageData}>
            <App />
        </RouterProvider>
    </ApplicationErrorBoundary>
);
