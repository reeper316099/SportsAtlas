import { api } from "../bridge";
import { h } from "../dom";
import type { Guide } from "../schema";

/** The quiz: Go does the grading, this draws questions and results. */
export function quiz({ sport }: Guide): Node[] {
  const feedback = sport.quiz.map(() => h("p", { role: "status" }));
  const form = h("form");
  sport.quiz.forEach((question, number) => {
    const set = h("fieldset", {}, h("legend", {}, `${String(number + 1)}. ${question.prompt}`));
    question.choices.forEach((choice, index) => {
      const input = h("input", {
        type: "radio",
        name: `q${String(number)}`,
        value: String(index),
      });
      set.append(h("label", {}, input, ` ${choice}`));
    });
    const slot = feedback[number];
    if (slot) set.append(slot);
    form.append(set);
  });
  const score = h("p", { role: "status" });
  form.append(h("button", { type: "submit" }, "Check answers"), score);

  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const data = new FormData(form);
    const chosen = sport.quiz.map((_, number) => {
      const value = data.get(`q${String(number)}`);
      return typeof value === "string" ? Number(value) : -1;
    });
    api
      .grade(sport.id, chosen)
      .then((graded) => {
        graded.results.forEach((result, number) => {
          const slot = feedback[number];
          if (!slot) return;
          const right = sport.quiz[number]?.choices[result.answer] ?? "";
          const verdict = result.correct ? "✓ Correct." : `✗ The answer is "${right}".`;
          slot.textContent = `${verdict} ${result.explanation}`;
          slot.className = result.correct ? "W" : "L";
        });
        score.textContent = `Score: ${String(graded.score)} of ${String(sport.quiz.length)}`;
      })
      .catch((error: unknown) => {
        score.textContent = "Could not grade the quiz.";
        console.error(error);
      });
  });
  return [form];
}
