using System.Net;
using System.Net.Sockets;
using System.Text;

class TcpListenerExample
{
    static async Task Main()
    {
        Console.WriteLine("listening...");

        TcpListener listener = new TcpListener(IPAddress.Any, 7000);
        listener.Start();


        TcpClient client = await listener.AcceptTcpClientAsync();

        Console.WriteLine($"Accepted connection from {client.Client.RemoteEndPoint}");
        byte[] buffer = new byte[15];
        int n = await client.GetStream().ReadAsync(buffer, 0, buffer.Length);
        Console.WriteLine(
            $"read: {n}, $addr: {client.Client.RemoteEndPoint}, " +
            $"data: [{BitConverter.ToString(buffer, 0, n)}], " +
            $"decoded: {Encoding.UTF8.GetString(buffer, 1, n - 1)}"
        );
        client.Close();
    }
}
