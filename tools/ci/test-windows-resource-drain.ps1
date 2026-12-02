[CmdletBinding()]
param()
Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'
. (Join-Path $PSScriptRoot 'windows-resource-process.ps1')
$production = Get-Content -Raw (Join-Path $PSScriptRoot 'windows-resource-process.ps1')
$begin = $production.IndexOf("using System.IO;")
$end = $production.IndexOf("'@", $begin)
$helper = $production.Substring($begin, $end - $begin)
$test = @'
using System;
using System.IO;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
public sealed class AsdBlockingRead : Stream {
    readonly CountdownEvent entered;
    readonly ManualResetEventSlim release;
    public AsdBlockingRead(CountdownEvent entered, ManualResetEventSlim release) { this.entered=entered; this.release=release; }
    public override int Read(byte[] b,int o,int n) { entered.Signal(); release.Wait(); return 0; }
    public override bool CanRead=>true; public override bool CanSeek=>false; public override bool CanWrite=>false;
    public override long Length=>throw new NotSupportedException();
    public override long Position {get=>throw new NotSupportedException();set=>throw new NotSupportedException();}
    public override void Flush(){} public override long Seek(long o,SeekOrigin w)=>throw new NotSupportedException();
    public override void SetLength(long n)=>throw new NotSupportedException();
    public override void Write(byte[] b,int o,int n)=>throw new NotSupportedException();
}
public static class AsdDrainRegression {
    static bool Probe(bool dedicated,int count) {
        using(var entered=new CountdownEvent(count)) using(var release=new ManualResetEventSlim(false)) {
            var tasks=Enumerable.Range(0,count).Select(i=> {
                var input=new AsdBlockingRead(entered,release);
                return dedicated ? AsdResourcePipeDrainer.Drain(input) : input.CopyToAsync(Stream.Null);
            }).ToArray();
            Task control=null;
            try {
                if(dedicated) {
                    if(!entered.Wait(5000)) throw new Exception("Dedicated readers did not reach the blocking boundary");
                } else {
                    var until=DateTime.UtcNow.AddSeconds(5);
                    int available,io;
                    do { ThreadPool.GetAvailableThreads(out available,out io); if(available==0 && entered.CurrentCount<count) break; Thread.Sleep(10); } while(DateTime.UtcNow<until);
                    if(available!=0) throw new Exception("Legacy readers did not occupy the controlled pool");
                }
                control=Task.Run(()=>42);
                return control.Wait(500);
            } finally {
                release.Set();
                if(!Task.WaitAll(tasks,5000)) throw new Exception("Readers did not join");
                if(control!=null && !control.Wait(5000)) throw new Exception("Control continuation did not join");
            }
        }
    }
    public static string Run() {
        int minWorker,minIO,maxWorker,maxIO;
        ThreadPool.GetMinThreads(out minWorker,out minIO); ThreadPool.GetMaxThreads(out maxWorker,out maxIO);
        int bound=Math.Max(Environment.ProcessorCount,4);
        try {
            if(!ThreadPool.SetMinThreads(1,minIO) || !ThreadPool.SetMaxThreads(bound,maxIO)) throw new Exception("Pool control unavailable");
            if(Probe(false,bound)) throw new Exception("Legacy blocking-read pool starvation was not reproduced");
            if(!Probe(true,bound)) throw new Exception("Dedicated readers starved the control continuation");
            return "Legacy shared-pool starvation reproduced; dedicated readers preserved control progress; all readers joined.";
        } finally { ThreadPool.SetMaxThreads(maxWorker,maxIO); ThreadPool.SetMinThreads(minWorker,minIO); }
    }
}
'@
Add-Type -TypeDefinition ($test.Substring(0, $test.IndexOf('public sealed')) + $helper.Replace('using System.IO;', '').Replace('using System.Threading;', '').Replace('using System.Threading.Tasks;', '') + $test.Substring($test.IndexOf('public sealed')))
[AsdDrainRegression]::Run()
