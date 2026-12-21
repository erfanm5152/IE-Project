import React, { lazy, Suspense } from "react";
import ReactDOM from "react-dom";
import { Provider } from "react-redux";

import store from "./redux/store";
import { missingFirebaseSettings } from "./clientConfig";

const App = lazy(() => import("./App"));

function Startup() {
  if (missingFirebaseSettings.length) {
    return (
      <main>
        <h1>Messenger setup</h1>
        <p>Copy .env.example to .env.local and fill in these Firebase settings.</p>
        <ul>
          {missingFirebaseSettings.map((name) => <li key={name}>{name}</li>)}
        </ul>
        <p>Restart the development server after changing the configuration.</p>
      </main>
    );
  }

  return (
    <Suspense fallback={<p>Loading messenger…</p>}>
      <App />
    </Suspense>
  );
}

ReactDOM.render(
  <Provider store={store}>
    <Startup />
  </Provider>,
  document.getElementById("root"),
);
