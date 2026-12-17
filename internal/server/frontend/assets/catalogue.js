// Only an explicit presentation page/game initialization loads the catalogue.
// All recording URLs are application-generated, authenticated and same-origin.
export async function loadCatalogue(signal) {
  const response = await fetch("/presentation/catalogue", { signal });
  if (!response.ok) throw new Error("Presentation catalogue unavailable");
  return response.json();
}
