# frozen_string_literal: true

module ::DisgoOracle
  # Records every PrettyText::Helpers call the markdown JS makes during one
  # PrettyText.cook.
  #
  # create_es6_context attaches `PrettyText::Helpers.method(name)` into V8.
  # A Method object keeps the definition it resolved at creation, so wrapping
  # after a context exists would not intercept. We therefore prepend a
  # pass-through wrapper on Helpers' singleton class at boot and reset the
  # context, so every context built afterwards attaches the wrapper.
  # The wrapper records only while a recording is active.
  module CookRecorder
    @lock = Mutex.new
    @calls = nil

    class << self
      attr_reader :calls

      def install!
        names = ::PrettyText::Helpers.instance_methods(false)
        wrapper =
          Module.new do
            names.each do |name|
              define_method(name) do |*args, **kwargs, &blk|
                result = kwargs.empty? ? super(*args, &blk) : super(*args, **kwargs, &blk)
                ::DisgoOracle::CookRecorder.record(name, args, result)
                result
              end
            end
          end
        ::PrettyText::Helpers.singleton_class.prepend(wrapper)
        ::PrettyText.reset_context
        names
      end

      def record(name, args, result)
        list = @calls
        list << { method: name.to_s, args: args, result: result } if list
      end

      # Cooks raw with opts; returns [cooked, error, calls]. Serialised so the
      # recording only sees this cook's calls.
      def cook(raw, opts)
        @lock.synchronize do
          @calls = []
          begin
            cooked = ::PrettyText.cook(raw, opts)
            [cooked, nil, @calls]
          rescue StandardError => e
            [nil, "#{e.class}: #{e.message}", @calls]
          ensure
            @calls = nil
          end
        end
      end
    end
  end
end
