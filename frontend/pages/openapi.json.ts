import type { GetServerSideProps } from "next";
import spec from "../../docs/openapi.json";
export const getServerSideProps: GetServerSideProps = async ({ res }) => {
  res.setHeader("Content-Type", "application/json");
  res.end(JSON.stringify({ ...spec, servers: [{ url: "/api" }] }));
  return { props: {} };
};
export default function Schema() {
  return null;
}
