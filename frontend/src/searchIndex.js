import algoliasearch from "algoliasearch";
import { algoliaSearchApp, algoliaSearchKey } from "./clientConfig";

const index = algoliaSearchApp && algoliaSearchKey
  ? algoliasearch(algoliaSearchApp, algoliaSearchKey).initIndex("users")
  : { search: async () => ({ hits: [] }) };

export default index;
