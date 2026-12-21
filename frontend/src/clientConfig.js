export const firebaseConfig = {
  apiKey: process.env.REACT_APP_FIREBASE_API_KEY,
  authDomain: process.env.REACT_APP_FIREBASE_AUTH_DOMAIN,
  projectId: process.env.REACT_APP_FIREBASE_PROJECT_ID,
  storageBucket: process.env.REACT_APP_FIREBASE_STORAGE_BUCKET,
  messagingSenderId: process.env.REACT_APP_FIREBASE_MESSAGING_SENDER_ID,
  appId: process.env.REACT_APP_FIREBASE_APP_ID,
  measurementId: process.env.REACT_APP_FIREBASE_MEASUREMENT_ID,
};

export const missingFirebaseSettings = [
  ["REACT_APP_FIREBASE_API_KEY", firebaseConfig.apiKey],
  ["REACT_APP_FIREBASE_AUTH_DOMAIN", firebaseConfig.authDomain],
  ["REACT_APP_FIREBASE_PROJECT_ID", firebaseConfig.projectId],
  ["REACT_APP_FIREBASE_APP_ID", firebaseConfig.appId],
].filter(([, value]) => !value).map(([name]) => name);

export const socketUrl = process.env.REACT_APP_SOCKET_URL;
export const algoliaSearchApp = process.env.REACT_APP_ALGOLIA_APP_ID;
export const algoliaSearchKey = process.env.REACT_APP_ALGOLIA_SEARCH_KEY;
