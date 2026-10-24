<script lang="ts">
    let count = 0;
    function add() {
        count += 1;
    }
</script>

<button on:click={add}>{count}</button>
