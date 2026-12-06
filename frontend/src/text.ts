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

export interface MentionPart {
  text: string;
  name?: string;
}

/** Cuts play text into plain pieces and the pieces that name a player. */
export function splitMentions(
  source: string,
  mentions: { name: string; match: string }[],
): MentionPart[] {
  const found = mentions
    .flatMap(({ name, match }) => {
      // Skips a hit that is only the start or end of a longer name.
      const joins = /[\p{L}'-]/u;
      for (let at = source.indexOf(match); at >= 0; at = source.indexOf(match, at + 1)) {
        const end = at + match.length;
        if (!joins.test(source.charAt(at - 1)) && !joins.test(source.charAt(end))) {
          return [{ name, at, end }];
        }
      }
      return [];
    })
    .sort((a, b) => a.at - b.at);
  const parts: MentionPart[] = [];
  let done = 0;
  for (const { name, at, end } of found) {
    if (at < done) continue;
    if (at > done) parts.push({ text: source.slice(done, at) });
    parts.push({ text: source.slice(at, end), name });
    done = end;
  }
  if (done < source.length) parts.push({ text: source.slice(done) });
  return parts;
}
