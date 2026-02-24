<script lang="ts">
  export let label: string
  export let color: 'default' | 'red' | 'yellow' | 'green' | 'blue' = 'default'
</script>

<span class="badge badge-{color}">{label}</span>

<style>
  .badge {
    display: inline-block;
    padding: 2px 8px;
    border-radius: 9999px;
    font-size: 0.75rem;
    font-weight: 500;
    line-height: 1.4;
  }
  .badge-default { background: #e5e7eb; color: #374151; }
  .badge-red     { background: #fee2e2; color: #991b1b; }
  .badge-yellow  { background: #fef9c3; color: #854d0e; }
  .badge-green   { background: #dcfce7; color: #166534; }
  .badge-blue    { background: #dbeafe; color: #1e40af; }
</style>
