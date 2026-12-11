import { nextTick, ref, useTemplateRef } from 'vue';

export function useInlineEdit(inputRef: string, save: (value: string) => void) {
    const editing = ref(false);
    const draft = ref('');
    const input = useTemplateRef<HTMLInputElement>(inputRef);

    async function start(value: string) {
        draft.value = value;
        editing.value = true;
        await nextTick();
        input.value?.focus();
    }

    function commit() {
        if (!editing.value) return;
        editing.value = false;
        save(draft.value);
    }

    function cancel() {
        editing.value = false;
    }

    return { editing, draft, start, commit, cancel };
}
