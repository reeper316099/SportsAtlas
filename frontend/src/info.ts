import { z } from "zod";

/** Shape of App.Info from Go; checked at runtime because TypeScript types vanish. */
export const infoSchema = z.object({ name: z.string().min(1), disclaimer: z.string().min(1) });

export type Info = z.infer<typeof infoSchema>;

/** Validates whatever the Go side returned so a mismatch fails loudly. */
export function parseInfo(raw: unknown): Info {
  return infoSchema.parse(raw);
}
