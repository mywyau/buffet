export default defineEventHandler((event) => {
  const url = getRequestURL(event);
  return proxyRequest(
    event,
    useRuntimeConfig(event).apiOrigin + url.pathname + url.search,
  );
});
