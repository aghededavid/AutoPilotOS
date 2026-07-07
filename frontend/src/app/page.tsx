import React from 'react';

export default function Home() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center p-24 bg-gradient-to-b from-background to-background/80">
      <div className="z-10 max-w-5xl w-full items-center justify-between font-mono text-sm lg:flex">
        <p className="fixed left-0 top-0 flex w-full justify-center border-b border-white/10 bg-gradient-to-b from-zinc-900 pb-6 pt-8 backdrop-blur-2xl lg:static lg:w-auto lg:rounded-xl lg:border lg:bg-zinc-900/50 lg:p-4">
          Enterprise Autopilot Agent&nbsp;
          <code className="font-mono font-bold text-primary">v1.0.0</code>
        </p>
      </div>

      <div className="relative flex flex-col place-items-center mt-32 mb-32">
        <h1 className="text-6xl font-extrabold tracking-tight text-transparent bg-clip-text bg-gradient-to-r from-blue-400 to-indigo-600 mb-6">
          Autonomous Enterprise Workflows
        </h1>
        <p className="text-xl text-muted-foreground text-center max-w-2xl mb-12">
          Intelligent agents capable of understanding natural language requests, making decisions, and invoking tools securely.
        </p>
        
        <div className="flex gap-4">
          <button className="px-8 py-4 bg-primary text-primary-foreground rounded-lg font-medium hover:bg-primary/90 transition-all duration-200 shadow-lg shadow-primary/20">
            Go to Dashboard
          </button>
          <button className="px-8 py-4 bg-secondary text-secondary-foreground rounded-lg font-medium hover:bg-secondary/80 transition-all duration-200">
            Documentation
          </button>
        </div>
      </div>

      <div className="mb-32 grid text-center lg:max-w-5xl lg:w-full lg:mb-0 lg:grid-cols-3 lg:text-left gap-8">
        <div className="group rounded-xl border border-white/10 bg-white/5 px-5 py-6 transition-colors hover:border-white/20 hover:bg-white/10">
          <h2 className="mb-3 text-2xl font-semibold text-white">
            Secure & Compliant <span className="inline-block transition-transform group-hover:translate-x-1 motion-reduce:transform-none">-&gt;</span>
          </h2>
          <p className="m-0 text-sm text-muted-foreground">
            Enterprise RBAC, KMS envelope encryption, and comprehensive audit logs built-in.
          </p>
        </div>

        <div className="group rounded-xl border border-white/10 bg-white/5 px-5 py-6 transition-colors hover:border-white/20 hover:bg-white/10">
          <h2 className="mb-3 text-2xl font-semibold text-white">
            Human-in-the-Loop <span className="inline-block transition-transform group-hover:translate-x-1 motion-reduce:transform-none">-&gt;</span>
          </h2>
          <p className="m-0 text-sm text-muted-foreground">
            Multi-stage approval workflows ensure agents never take destructive actions without oversight.
          </p>
        </div>

        <div className="group rounded-xl border border-white/10 bg-white/5 px-5 py-6 transition-colors hover:border-white/20 hover:bg-white/10">
          <h2 className="mb-3 text-2xl font-semibold text-white">
            Temporal Workflows <span className="inline-block transition-transform group-hover:translate-x-1 motion-reduce:transform-none">-&gt;</span>
          </h2>
          <p className="m-0 text-sm text-muted-foreground">
            Durable executions that can run for days, survive restarts, and manage complex state.
          </p>
        </div>
      </div>
    </div>
  );
}
