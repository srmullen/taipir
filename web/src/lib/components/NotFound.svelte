<script lang="ts">
  let { message }: { message: string } = $props()
</script>

<div class="not-found" data-testid="not-found">
  <p>{message}</p>
</div>

<style>
  .not-found {
    display: flex;
    justify-content: center;
    padding: 60px 20px;
    color: #6b7280;
    font-size: 0.95rem;
  }
</style>
