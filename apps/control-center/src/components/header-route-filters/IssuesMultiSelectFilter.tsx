import { useState } from "react";
import { Check, ChevronDown } from "lucide-react";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@repo/ui/components/dialog";
import { STATIC_ISSUE_CATEGORIES } from "@repo/ui/lib/update-options";
import { FILTER_LABEL_CLASS, FILTER_TRIGGER_CLASS } from "../OperationalFilterBar";

type IssuesMultiSelectFilterProps = {
  selectedIssueOptionIds: number[];
  onChange: (optionIds: number[]) => void;
};

// Multi-select issues filter button + dialog matching /give-update
export function IssuesMultiSelectFilter({
  selectedIssueOptionIds,
  onChange,
}: IssuesMultiSelectFilterProps) {
  const [isOpen, setIsOpen] = useState(false);
  const [expandedCategoryIds, setExpandedCategoryIds] = useState<number[]>([1]);

  const toggleCategoryExpand = (catId: number) => {
    setExpandedCategoryIds((prev) =>
      prev.includes(catId) ? prev.filter((id) => id !== catId) : [...prev, catId],
    );
  };

  const toggleIssueOption = (optId: number) => {
    if (selectedIssueOptionIds.includes(optId)) {
      onChange(selectedIssueOptionIds.filter((id) => id !== optId));
    } else {
      onChange([...selectedIssueOptionIds, optId]);
    }
  };

  const getTriggerLabel = () => {
    const count = selectedIssueOptionIds.length;
    if (count === 0) return "All types";
    if (count === 1) {
      for (const cat of STATIC_ISSUE_CATEGORIES) {
        const found = cat.options.find((o) => o.id === selectedIssueOptionIds[0]);
        if (found) return found.name;
      }
    }
    return `${count} issues selected`;
  };

  return (
    <>
      <div className="space-y-1">
        <span className={FILTER_LABEL_CLASS}>Type of issues:</span>
        <button
          type="button"
          onClick={() => setIsOpen(true)}
          className={`${FILTER_TRIGGER_CLASS} relative flex items-center text-left`}
        >
          <span className="truncate">{getTriggerLabel()}</span>
          <ChevronDown className="pointer-events-none absolute right-3 size-3.5 text-c-80" />
        </button>
      </div>

      <Dialog open={isOpen} onOpenChange={setIsOpen}>
        <DialogContent className="max-w-md w-[92vw] p-5 rounded-2xl bg-card border border-border flex flex-col max-h-[85vh]">
          <DialogHeader className="shrink-0 pb-2 flex-col items-start px-0 pt-0 gap-1">
            <DialogTitle className="text-xl font-bold text-foreground">
              Filter by issues
            </DialogTitle>
            <p className="text-xs text-muted-foreground">
              Select all issues you want to filter by
            </p>
          </DialogHeader>

          <div className="overflow-y-auto pr-1 flex-1 my-2 divide-y divide-border">
            {STATIC_ISSUE_CATEGORIES.map((cat) => {
              const isExpanded = expandedCategoryIds.includes(cat.id);
              const selectedCount = cat.options.filter((o) =>
                selectedIssueOptionIds.includes(o.id),
              ).length;

              return (
                <div key={cat.id} className="py-2.5">
                  <button
                    type="button"
                    onClick={() => toggleCategoryExpand(cat.id)}
                    className="w-full flex items-center justify-between py-2 px-1 text-left cursor-pointer rounded-lg hover:bg-muted/40 transition"
                  >
                    <div className="flex items-center gap-2">
                      <span className="text-sm font-bold text-foreground">
                        {cat.name}
                      </span>
                      {selectedCount > 0 && (
                        <span className="size-5 rounded-full bg-primary text-primary-foreground text-xs font-bold flex items-center justify-center">
                          {selectedCount}
                        </span>
                      )}
                    </div>
                    <ChevronDown
                      className={`size-4 text-muted-foreground transition-transform duration-200 ${
                        isExpanded ? "rotate-180" : ""
                      }`}
                    />
                  </button>

                  {isExpanded && (
                    <div className="space-y-1.5 pt-2 pb-1">
                      {cat.options.map((opt) => {
                        const isSelected = selectedIssueOptionIds.includes(opt.id);

                        return (
                          <button
                            key={opt.id}
                            type="button"
                            onClick={() => toggleIssueOption(opt.id)}
                            className={`w-full bg-sidebar-softer text-left p-3 rounded-xl transition flex items-center justify-between gap-3 cursor-pointer ${
                              isSelected
                                ? "bg-primary/10 dark:bg-primary/20"
                                : "hover:bg-muted/50 bg-background"
                            }`}
                          >
                            <p className="text-xs font-medium text-foreground">
                              {opt.name}
                            </p>
                            <span
                              className={`size-5 rounded-md border flex items-center justify-center shrink-0 transition ${
                                isSelected
                                  ? "bg-primary border-primary text-primary-foreground"
                                  : "border-muted-foreground/40 bg-transparent"
                              }`}
                            >
                              {isSelected && <Check className="size-3.5 stroke-3" />}
                            </span>
                          </button>
                        );
                      })}
                    </div>
                  )}
                </div>
              );
            })}
          </div>

          <div className="pt-3 border-t border-border shrink-0 flex items-center justify-between gap-3">
            <span className="text-xs text-muted-foreground font-medium">
              {selectedIssueOptionIds.length} selected
            </span>
            <div className="flex items-center gap-2">
              {selectedIssueOptionIds.length > 0 && (
                <button
                  type="button"
                  onClick={() => onChange([])}
                  className="px-3 py-2 rounded-xl text-xs font-semibold text-muted-foreground hover:text-foreground hover:bg-muted/50 transition cursor-pointer"
                >
                  Clear
                </button>
              )}
              <button
                type="button"
                onClick={() => setIsOpen(false)}
                className="px-5 py-2.5 rounded-xl bg-primary text-primary-foreground font-semibold text-sm hover:opacity-90 transition cursor-pointer"
              >
                Done
              </button>
            </div>
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}
