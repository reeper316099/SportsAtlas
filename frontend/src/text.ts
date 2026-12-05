/** A piece of guide text: plain words, or words that link to a glossary term. */
export interface Part {
  text: string;
  term?: string;
}

const link = /\[\[([^\]|]+)(?:\|([^\]]+))?\]\]/g;

/** Splits "a [[id|words]] b" into parts; without words the term's own name is shown. */
export function splitLinks(source: string, nameOf: (id: string) => string): Part[] {
  const parts: Part[] = [];
  let end = 0;
  for (const match of source.matchAll(link)) {
    const [whole, id = "", words] = match;
    if (match.index > end) parts.push({ text: source.slice(end, match.index) });
    let shown = words ?? nameOf(id).toLowerCase();
    // A term that starts a sentence keeps its capital.
    if (words === undefined && /(^|[.!?]\s)$/.test(source.slice(0, match.index))) {
      shown = shown.charAt(0).toUpperCase() + shown.slice(1);
    }
    parts.push({ text: shown, term: id });
    end = match.index + whole.length;
  }
  if (end < source.length) parts.push({ text: source.slice(end) });
  return parts;
}
